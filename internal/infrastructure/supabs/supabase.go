package supabs

import (
	"ai-tutor-backend/internal/config"
	"ai-tutor-backend/internal/helper"
	"ai-tutor-backend/internal/log"
	"context"

	"github.com/supabase-community/supabase-go"
)

type SupabaseClient struct {
	Url string 
	Key string 
	Logger log.Logger
} 

func NewSupabaseClient(cfg *config.SupabaseConfig, logger log.Logger) (SupabaseClient){ 
	return SupabaseClient{
		Url: cfg.Url,
		Key: cfg.Key,
		Logger: logger,
	}
}

func (c SupabaseClient) GetClient(ctx context.Context) (*supabase.Client, error) {
	accessToken := helper.GetAccessToken(ctx)

	return supabase.NewClient(c.Url, c.Key, &supabase.ClientOptions{
		Headers: map[string]string{
			"Authorization": "Bearer " + accessToken,
		},
	})
}