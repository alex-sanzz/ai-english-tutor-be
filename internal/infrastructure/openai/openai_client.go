package openai

import (
	"ai-tutor-backend/internal/apperr"
	"ai-tutor-backend/internal/config"
	"ai-tutor-backend/internal/dto"
	"ai-tutor-backend/internal/log"
	"ai-tutor-backend/internal/models"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
	"github.com/usrbinsam/ijson"
	"go.uber.org/zap"
)

type OpenAiClient struct {
	client openai.Client
	config *config.ConfigApp
	logger log.Logger
}

func NewOpenAiClient(c openai.Client, config *config.ConfigApp, logger log.Logger) *OpenAiClient {
	return &OpenAiClient{
		client: c,
		config: config,
		logger: logger,
	}
}

func (c *OpenAiClient) StreamTTS(ctx context.Context, text string) (io.ReadCloser, error){
	response, err := c.client.Audio.Speech.New(context.Background(), openai.AudioSpeechNewParams{
		Model: openai.SpeechModelGPT4oMiniTTS,
		Voice: openai.AudioSpeechNewParamsVoiceAlloy,
		Input: text,
		Instructions: openai.String("Speak in a slow tempo."),
		ResponseFormat: openai.AudioSpeechNewParamsResponseFormatPCM,
	})

	if err != nil {
		return nil, apperr.Internal(fmt.Errorf("openai client stream tts error: %w", err))
	}

	return response.Body, nil 

	

}

func (c *OpenAiClient) AskQuestion(ctx context.Context, systemPrompt, userResponse, aiResponse string) (string, error){

	openAiMessages := make([]openai.ChatCompletionMessageParamUnion, 0, 3)

	if systemPrompt != "" {
		openAiMessages = append(openAiMessages, openai.ChatCompletionMessageParamUnion{
			// if the chat comes from user then you should use ofUser
			// But if it comes from an AI, then you should use OfAssistant
			OfSystem: &openai.ChatCompletionSystemMessageParam{
				Content: openai.ChatCompletionSystemMessageParamContentUnion{
					OfString: openai.String(systemPrompt),
				},
			},
		})
	}

	if aiResponse != "" {
		openAiMessages = append(openAiMessages, openai.ChatCompletionMessageParamUnion{
			// if the chat comes from user then you should use ofUser
			// But if it comes from an AI, then you should use OfAssistant
			OfAssistant: &openai.ChatCompletionAssistantMessageParam{
				Content: openai.ChatCompletionAssistantMessageParamContentUnion{
					OfString: openai.String(aiResponse),
				},
			},
		})
	}

	if userResponse != "" {

		openAiMessages = append(openAiMessages, openai.ChatCompletionMessageParamUnion{
			// if the chat comes from user then you should use ofUser
			// But if it comes from an AI, then you should use OfAssistant
			OfUser: &openai.ChatCompletionUserMessageParam{
				Content: openai.ChatCompletionUserMessageParamContentUnion{
					OfString: openai.String(userResponse),
				},
			},
		})

		
	}

	resp, err := c.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
        Model: c.config.OpenAi.Model,
        Messages: openAiMessages,
    })

	if err != nil {
		return "", apperr.Internal(err)
	}

	if len(resp.Choices) == 0 {
        return "", apperr.Internal(errors.New("no response from OpenAI"))
    }

	return resp.Choices[0].Message.Content, nil

	
}

func (c *OpenAiClient) GenerateAnswer(ctx context.Context, systemPrompt, userResponse string, recentMessages []*models.Chat) (string, error) {
	openAiMessages := make([]openai.ChatCompletionMessageParamUnion, 0, len(recentMessages))

	openAiMessages = append(openAiMessages, openai.ChatCompletionMessageParamUnion{
		// if the chat comes from user then you should use ofUser
		// But if it comes from an AI, then you should use OfAssistant
		OfSystem: &openai.ChatCompletionSystemMessageParam{
			Content: openai.ChatCompletionSystemMessageParamContentUnion{
				OfString: openai.String(systemPrompt),
			},
		},
	})
	
	for _, msg := range recentMessages {
		switch msg.Role {
		case "user":
			openAiMessages = append(openAiMessages, openai.ChatCompletionMessageParamUnion{
				// if the chat comes from user then you should use ofUser
				// But if it comes from an AI, then you should use OfAssistant
				OfUser: &openai.ChatCompletionUserMessageParam{
					Content: openai.ChatCompletionUserMessageParamContentUnion{
						OfString: openai.String(msg.Message),
					},
				},
			})
		case "assistant":
			openAiMessages = append(openAiMessages, openai.ChatCompletionMessageParamUnion{
				// if the chat comes from user then you should use ofUser
				// But if it comes from an AI, then you should use OfAssistant
				OfAssistant: &openai.ChatCompletionAssistantMessageParam{
					Content: openai.ChatCompletionAssistantMessageParamContentUnion{
						OfString: openai.String(msg.Message),
					},
				},
			})
		}
	}

	openAiMessages = append(openAiMessages, openai.ChatCompletionMessageParamUnion{
		// if the chat comes from user then you should use ofUser
		// But if it comes from an AI, then you should use OfAssistant
		OfUser: &openai.ChatCompletionUserMessageParam{
			Content: openai.ChatCompletionUserMessageParamContentUnion{
				OfString: openai.String(userResponse),
			},
		},
	})

	response, err := c.client.Chat.Completions.New(
		ctx, 
		openai.ChatCompletionNewParams{
			Model: c.config.OpenAi.Model,
			Messages: openAiMessages,
		},
	)

	if err != nil {
		return "", apperr.Internal(fmt.Errorf("open ai client generate answer method error: %w", err))
	}

	return response.Choices[0].Message.Content, nil

}

func (c *OpenAiClient) GenerateAnswerWithStructuredOutput(ctx context.Context, systemPrompt, userResponse string, recentMessages []*models.Chat, schemaName string, schema map[string]any, destination any) error{
	openAiMessages := responses.ResponseInputParam{}
	
	for _, msg := range recentMessages {
		openAiMessages = append(openAiMessages, responses.ResponseInputItemParamOfMessage(
			msg.Message, responses.EasyInputMessageRole(msg.Role),
		))
	}

	openAiMessages = append(openAiMessages, responses.ResponseInputItemParamOfMessage(
		userResponse, responses.EasyInputMessageRoleUser,
	))

	response, err := c.client.Responses.New(ctx, responses.ResponseNewParams{
		Model: c.config.OpenAi.Model,
		Instructions: openai.String(systemPrompt),
		Input: responses.ResponseNewParamsInputUnion{
			OfInputItemList: openAiMessages,
		},
		Text: responses.ResponseTextConfigParam{
			Format: responses.ResponseFormatTextConfigUnionParam{
				OfJSONSchema: &responses.ResponseFormatTextJSONSchemaConfigParam{
					Name: schemaName,
					Schema: schema,
				},
			},
		},
	})

	if err != nil {
		return apperr.Internal(fmt.Errorf("open ai client generate answer with structured output method error: %w", err))
	}

	// It handles when the http is successful, but openai is actually not finished generating answer
	if response.Status != "completed" {
		return apperr.Internal(fmt.Errorf("open ai client generate answer with structured output method error: unexpected error status '%s'", response.Status))
	}

	// Sometimes the llm can reject user request (for safety reason)
	for _, item := range response.Output {
		if item.Type == "message" {
			for _, content := range item.Content {
				if content.Type == "refusal" {
					return apperr.Internal(fmt.Errorf("open ai client generate answer with structured output method error: open ai refuse to response the request"))
				}
			}
		}
	}

	output := response.OutputText()

	return json.Unmarshal([]byte(output), &destination)
}

func (c *OpenAiClient) ChatStream(ctx context.Context, systemPrompt string, message []*models.Chat, onChunk func(string) error, onFinish func(string) error) error{
	
	partialJsonParserBuilder := ijson.NewJSONBuilder[json.RawMessage](json.Unmarshal)

	openAiMessages := make([]openai.ChatCompletionMessageParamUnion, 0, len(message))

	openAiMessages = append(openAiMessages, openai.ChatCompletionMessageParamUnion{
		// if the chat comes from user then you should use ofUser
		// But if it comes from an AI, then you should use OfAssistant
		OfSystem: &openai.ChatCompletionSystemMessageParam{
			Content: openai.ChatCompletionSystemMessageParamContentUnion{
				OfString: openai.String(systemPrompt),
			},
		},
	})
	
	for _, msg := range message {
		switch msg.Role {
		case "user":
			openAiMessages = append(openAiMessages, openai.ChatCompletionMessageParamUnion{
				// if the chat comes from user then you should use ofUser
				// But if it comes from an AI, then you should use OfAssistant
				OfUser: &openai.ChatCompletionUserMessageParam{
					Content: openai.ChatCompletionUserMessageParamContentUnion{
						OfString: openai.String(msg.Message),
					},
				},
			})
		case "assistant":
			openAiMessages = append(openAiMessages, openai.ChatCompletionMessageParamUnion{
				// if the chat comes from user then you should use ofUser
				// But if it comes from an AI, then you should use OfAssistant
				OfAssistant: &openai.ChatCompletionAssistantMessageParam{
					Content: openai.ChatCompletionAssistantMessageParamContentUnion{
						OfString: openai.String(msg.Message),
					},
				},
			})
		}
	}

	stream := c.client.Chat.Completions.NewStreaming(ctx, openai.ChatCompletionNewParams{
		Model: c.config.OpenAi.Model,
		// This messages is actually a chat histories
		// So all of previous messages should be inserted here
		// Union means the chat can have different kind
		// For example: it can be from human, ai, etc
		Messages: openAiMessages,
		ResponseFormat: openai.ChatCompletionNewParamsResponseFormatUnion{
			OfJSONSchema: &openai.ResponseFormatJSONSchemaParam{
				JSONSchema: openai.ResponseFormatJSONSchemaJSONSchemaParam{
					Name: "english_evaluation",
					Strict: openai.Bool(true),
					Schema: dto.EnglishEvaluationResponsJSON,
				},
			},
		},
	})

	if stream == nil {
		c.logger.Error("stream is nil")
		return errors.New("openai client chat stream: streaming returns nil")
	}

	fullSentences := ""
	defer stream.Close()
	
	for stream.Next() {
		event := stream.Current()

		for _, delta := range event.Choices{
			fullSentences += delta.Delta.Content
			partialJsonParserBuilder.Write(delta.Delta.Content)
			result, err := partialJsonParserBuilder.Value()

			if err != nil {
				continue
			}

			if err := onChunk(string(result)); err != nil {
				c.logger.Error("openai client chat stream onChunk error", zap.Error(err))
				return fmt.Errorf("openai client chat stream: %w", err)
			}

			
		}
	}


	if err := stream.Err(); err != nil {
		if !errors.Is(err, context.Canceled){
			c.logger.Error("openai client chat stream error (stream.Err() not nil)", zap.Error(err))
			return fmt.Errorf("openai client chat stream: %w", err)
		}
		
	}
	

	if err := onFinish(fullSentences); err != nil {
		c.logger.Error("openai client chat stream error (onFinish() not nil)", zap.Error(err))
		return fmt.Errorf("openai client chat stream: %w", err)
	}
	

	return nil

	
}

