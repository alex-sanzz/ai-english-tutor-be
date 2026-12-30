package service

import (
	"ai-tutor-backend/internal/config"
	"ai-tutor-backend/internal/dto"
	"ai-tutor-backend/internal/infrastructure"
	"ai-tutor-backend/internal/log"
	"ai-tutor-backend/internal/models"
	"ai-tutor-backend/internal/repository"
	"context"
	"encoding/base64"
	"fmt"

	"strconv"
	"strings"

	"time"

	"go.uber.org/zap"
)

type chatService struct {
	aiChatClient infrastructure.AiChatClient
	chatRepo repository.ChatRepository
	roomRepo repository.SessionRoomRepository
	transcribeService TranscribeService
	logger log.Logger
	cfg *config.AiConfig
}

func NewChatService(chatRepo repository.ChatRepository, aiChatClient infrastructure.AiChatClient, roomRepo repository.SessionRoomRepository, transcribeService TranscribeService, logger log.Logger, cfg *config.AiConfig) *chatService{
	return &chatService{
		chatRepo: chatRepo,
		aiChatClient: aiChatClient,
		roomRepo: roomRepo,
		transcribeService: transcribeService,
		logger: logger,
		cfg: cfg,
	}
}

func (s *chatService) AddInitialQuestion(ctx context.Context, sessionId string) (string, error){

	exist, err := s.chatRepo.CheckIfExist(ctx, sessionId)

	if err != nil {
		return "", fmt.Errorf("chat service impl add initial question method error: %w", err)
	}

	if exist {
		return "", nil
	}

	room, err := s.roomRepo.FindById(ctx, sessionId)
	
	if err != nil {
		return "", fmt.Errorf("chat service impl add initial question method error: %w", err)
	}

	initialResponse := ""
	systemPrompt := ""

	switch room.RoomType {
		case "basic":
			initialResponse = "the topic is " + room.Topic + ", give me first question, that can help the user practice english. Just ask the question, don't say anything beside the question"
			systemPrompt = "Just straight to the question"
		case "roleplay":
			initialResponse = "the scenario roleplay is " + room.Topic + " with the detailed context is " + room.DetailedContext + ", give me first question, that stimulate the roleplay that i had given. Just ask the question, don't say anything beside the question"
			systemPrompt = "Just straight to the question"
	}


	question, err := s.aiChatClient.GenerateAnswer(ctx, systemPrompt, initialResponse, nil)
	if err != nil {
		return "", fmt.Errorf("chat service impl add initial question method error: %w", err)
	}

	err = s.chatRepo.Create(ctx, &models.Chat{
		Message: question,
		SessionRoomId: sessionId,
		Role: "assistant",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})

	if err != nil {
		return "", fmt.Errorf("chat service impl add initial question method error: %w", err)
	}

	return question, nil
}

func (s *chatService) SendToAi(ctx context.Context, userResponse, sessionId string, aiConfig *dto.AiConfigDto) (*dto.EnglishEvaluationResponseDto, error){

	userTimeResponse := time.Now()

	room, err := s.roomRepo.FindById(ctx, sessionId)

	if err != nil {
		return nil, fmt.Errorf("chat service impl send to AI method error: %w", err)
	}

	prompt := s.cfg.EnglishEvaluationPrompt

	mainObjective := s.cfg.BasicConversationMainObjective
	mainRule := strings.ReplaceAll(s.cfg.BasicConversationMainRule, "{{topic}}", room.Topic)

	switch room.RoomType {
	case "roleplay", "scenario-based":
		mainObjective = s.cfg.RolePlayModeMainObjective
		mainRule = strings.ReplaceAll(s.cfg.ScenarioModeMainRule, "{{topic}}", room.Topic)
		mainRule = strings.ReplaceAll(mainRule, "{{scenario}}", room.DetailedContext)
	}

	prompt = strings.ReplaceAll(prompt, "{{main_rule}}", mainRule)

	replacer := strings.NewReplacer("{{topic}}", room.Topic, "{{main_objective}}", mainObjective, "{{alternative_version}}", strconv.FormatBool(aiConfig.AlternativeVersion), "{{alternative_count}}", aiConfig.NumOfAlternativeVersion, "{{cultural_context}}", aiConfig.CulturalContext, "{{paraphrase_version}}", strconv.FormatBool(aiConfig.ParaphraseVersion), "{{follow_up_question}}", "true")
	
	previousMessages, err := s.chatRepo.FindRecentMessages(ctx, sessionId, 25)

	if err != nil {
		return nil, fmt.Errorf("chat service impl send to AI method error: %w", err)
	}

	var englishEvaluationResponse dto.EnglishEvaluationResponseDto

	s.logger.Debug("prompt", zap.String("prompt", replacer.Replace(prompt)))

	err = s.aiChatClient.GenerateAnswerWithStructuredOutput(ctx, replacer.Replace(prompt), userResponse, previousMessages, "english_evaluation", dto.EnglishEvaluationResponsJSON, &englishEvaluationResponse)

	if err != nil {
		return nil, fmt.Errorf("chat service impl SendToAi method error: %w", err)
	}

	messages := []*models.Chat{
		{
			Message: userResponse,
			SessionRoomId: sessionId,
			Role: "user",
			CreatedAt: userTimeResponse,
			UpdatedAt: userTimeResponse,
		},
		{
			Message: englishEvaluationResponse.Reply,
			SessionRoomId: sessionId,
			Role: "assistant",
			Evaluation: &englishEvaluationResponse,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		
	}

	err = s.chatRepo.CreateBulk(ctx, messages)

	if err != nil {
		return nil, fmt.Errorf("chat service impl SendToAi method error: %w", err)
	}

	return &englishEvaluationResponse, nil
	
}	

func (s *chatService) SendEncodedAudioToAi(ctx context.Context, encodedAudioUserResponses, sessionId string, aiConfig *dto.AiConfigDto) (*dto.EnglishEvaluationResponseDto, error){

	userTimeResponse := time.Now()

	room, err := s.roomRepo.FindById(ctx, sessionId)

	if err != nil {
		return nil, fmt.Errorf("chat service impl send encoded audio method error: %w", err)
	}

	audioBytes, err := base64.StdEncoding.DecodeString(encodedAudioUserResponses)

	if err != nil {
		return nil, fmt.Errorf("chat service impl send encoded audio method error: %w", err)
	}

	if len(audioBytes) == 0 {
		return nil, fmt.Errorf("chat service impl send encoded audio method error: audio is empty")
	}

	uploadedFileUrl, err := s.transcribeService.UploadAudioFile(ctx, audioBytes)

	if err != nil {
		return nil, fmt.Errorf("chat service impl send encoded audio method error (when uploading audio): %w", err)
	}

	transcribedText, err := s.transcribeService.TranscribeAudio(ctx, uploadedFileUrl)

	if err != nil {
		return nil, fmt.Errorf("chat service impl send encoded audio method error (when transcribing audio): %w", err)
	}

	if transcribedText == "" {
		return nil, fmt.Errorf("chat service impl send encoded audio method error: transcribed text is empty")
	}

	prompt := s.cfg.EnglishEvaluationPrompt

	mainObjective := s.cfg.BasicConversationMainObjective
	mainRule := strings.ReplaceAll(s.cfg.BasicConversationMainRule, "{{topic}}", room.Topic)

	switch room.RoomType {
	case "roleplay", "scenario-based":
		mainObjective = s.cfg.RolePlayModeMainObjective
		mainRule = s.cfg.ScenarioModeMainRule
	}

	prompt = strings.ReplaceAll(prompt, "{{main_rule}}", mainRule)

	replacer := strings.NewReplacer("{{topic}}", room.Topic, "{{scenario}}", room.DetailedContext, "{{main_objective}}", mainObjective, "{{alternative_version}}", strconv.FormatBool(aiConfig.AlternativeVersion), "{{alternative_count}}", aiConfig.NumOfAlternativeVersion, "{{cultural_context}}", aiConfig.CulturalContext, "{{paraphrase_version}}", strconv.FormatBool(aiConfig.ParaphraseVersion), "{{follow_up_question}}", "true")
	
	previousMessages, err := s.chatRepo.FindRecentMessages(ctx, sessionId, 25)

	if err != nil {
		return nil, fmt.Errorf("chat service impl send encoded audio to AI method error: %w", err)
	}

	var englishEvaluationResponse dto.EnglishEvaluationResponseDto

	s.logger.Debug("prompt", zap.String("prompt", replacer.Replace(prompt)))

	err = s.aiChatClient.GenerateAnswerWithStructuredOutput(ctx, replacer.Replace(prompt), transcribedText, previousMessages, "english_evaluation", dto.EnglishEvaluationResponsJSON, &englishEvaluationResponse)

	if err != nil {
		return nil, fmt.Errorf("chat service impl send encoded audio method error: %w", err)
	}

	messages := []*models.Chat{
		{
			Message: transcribedText,
			SessionRoomId: sessionId,
			Role: "user",
			CreatedAt: userTimeResponse,
			UpdatedAt: userTimeResponse,
		},
		{
			Message: englishEvaluationResponse.Reply,
			SessionRoomId: sessionId,
			Role: "assistant",
			Evaluation: &englishEvaluationResponse,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		
	}

	err = s.chatRepo.CreateBulk(ctx, messages)

	if err != nil {
		return nil, fmt.Errorf("chat service impl send encoded audio method error: %w", err)
	}

	return &englishEvaluationResponse, nil
	
}	