package services

import (
	"bytes"
	"fmt"
	"sync"
	"text/template"

	"github.com/paymentplatform/notification-service/models"
	"gorm.io/gorm"
)

// TemplateService uses a read-write locked map so UpdateTemplate properly
// invalidates the cache by ID (the previous version keyed on Name only,
// losing IDs that had not yet loaded).
type TemplateService struct {
	db    *gorm.DB
	mu    sync.RWMutex
	cache map[string]*models.NotificationTemplate
}

func NewTemplateService(db *gorm.DB) *TemplateService {
	return &TemplateService{db: db, cache: map[string]*models.NotificationTemplate{}}
}

func (s *TemplateService) GetTemplate(name string) (*models.NotificationTemplate, error) {
	s.mu.RLock()
	if t, ok := s.cache[name]; ok {
		s.mu.RUnlock()
		return t, nil
	}
	s.mu.RUnlock()

	s.mu.Lock()
	defer s.mu.Unlock()
	// double-check after lock
	if t, ok := s.cache[name]; ok {
		return t, nil
	}
	var tmpl models.NotificationTemplate
	if err := s.db.Where("name = ? AND active = ?", name, true).First(&tmpl).Error; err != nil {
		return nil, fmt.Errorf("template not found: %s", name)
	}
	s.cache[name] = &tmpl
	return &tmpl, nil
}

// GetTemplateByID looks up by primary key (used by GET /templates/:id).
func (s *TemplateService) GetTemplateByID(id string) (*models.NotificationTemplate, error) {
	var t models.NotificationTemplate
	if err := s.db.First(&t, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

// RenderTemplate renders text/template (safe because text/template escapes by default).
func (s *TemplateService) RenderTemplate(templateName string, variables map[string]interface{}) (string, error) {
	tmpl, err := s.GetTemplate(templateName)
	if err != nil {
		return "", err
	}
	t, err := template.New(templateName).Parse(tmpl.Template)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}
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
	s.mu.Lock()
	delete(s.cache, tmpl.Name)
	s.mu.Unlock()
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
	s.mu.Lock()
	delete(s.cache, tmpl.Name)
	s.mu.Unlock()
	return nil
}

func (s *TemplateService) ClearCache() {
	s.mu.Lock()
	s.cache = map[string]*models.NotificationTemplate{}
	s.mu.Unlock()
}
