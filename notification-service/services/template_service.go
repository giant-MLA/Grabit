package services

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"

	"github.com/paymentplatform/notification-service/models"
	"gorm.io/gorm"
)

type TemplateService struct {
	db    *gorm.DB
	cache map[string]*models.NotificationTemplate
}

func NewTemplateService(db *gorm.DB) *TemplateService {
	return &TemplateService{
		db:    db,
		cache: make(map[string]*models.NotificationTemplate),
	}
}

func (s *TemplateService) GetTemplate(name string) (*models.NotificationTemplate, error) {
	// Check cache first
	if tmpl, exists := s.cache[name]; exists {
		return tmpl, nil
	}

	// Fetch from database
	var tmpl models.NotificationTemplate
	if err := s.db.Where("name = ? AND active = ?", name, true).First(&tmpl).Error; err != nil {
		return nil, fmt.Errorf("template not found: %s", name)
	}

	// Cache it
	s.cache[name] = &tmpl
	return &tmpl, nil
}

func (s *TemplateService) RenderTemplate(templateName string, variables map[string]interface{}) (string, error) {
	tmpl, err := s.GetTemplate(templateName)
	if err != nil {
		return "", err
	}

	// Parse template
	t, err := template.New(templateName).Parse(tmpl.Template)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	// Execute template
	var buf bytes.Buffer
	if err := t.Execute(&buf, variables); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

func (s *TemplateService) CreateTemplate(tmpl *models.NotificationTemplate) error {
	if err := s.db.Create(tmpl).Error; err != nil {
		return fmt.Errorf("failed to create template: %w", err)
	}

	// Invalidate cache
	delete(s.cache, tmpl.Name)
	return nil
}

func (s *TemplateService) UpdateTemplate(id string, updates map[string]interface{}) error {
	var tmpl models.NotificationTemplate
	if err := s.db.First(&tmpl, "id = ?", id).Error; err != nil {
		return fmt.Errorf("template not found: %w", err)
	}

	if err := s.db.Model(&tmpl).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update template: %w", err)
	}

	// Invalidate cache
	delete(s.cache, tmpl.Name)
	return nil
}

func (s *TemplateService) ClearCache() {
	s.cache = make(map[string]*models.NotificationTemplate)
}

// Helper function to replace variables in a simple way (without template engine)
func ReplaceVariables(text string, variables map[string]interface{}) string {
	result := text
	for key, value := range variables {
		placeholder := fmt.Sprintf("{{.%s}}", key)
		result = strings.ReplaceAll(result, placeholder, fmt.Sprintf("%v", value))
	}
	return result
}
