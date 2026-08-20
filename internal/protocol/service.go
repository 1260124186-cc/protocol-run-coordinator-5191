package protocol

import (
	"strings"
	"time"

	"example.com/protocol-run-coordinator/internal/model"
	"example.com/protocol-run-coordinator/internal/store"
)

type Service struct {
	store     *store.Memory
	ids       *store.IDs
	templates []model.Template
	now       func() time.Time
}

func NewService(memory *store.Memory, ids *store.IDs) *Service {
	return &Service{store: memory, ids: ids, templates: builtinTemplates(), now: time.Now}
}

// builtinTemplates 预置若干协议模板，供协调员基于模板登记协议
func builtinTemplates() []model.Template {
	steps := DemoSteps()
	return []model.Template{
		{ID: "tpl-flow", Name: "流式实验模板", Goal: "验证信号采集", StepIDs: stepIDs(steps)},
		{ID: "tpl-baseline", Name: "基线测量模板", Goal: "建立基线", StepIDs: stepIDs(steps)},
	}
}

func stepIDs(steps []model.Step) []string {
	ids := make([]string, 0, len(steps))
	for _, step := range steps {
		ids = append(ids, step.ID)
	}
	return ids
}

// Templates 返回可用的协议模板清单
func (service *Service) Templates() []model.Template {
	return append([]model.Template(nil), service.templates...)
}

// ValidateTemplate 校验模板引用的步骤是否合法，供协调员预检使用
func (service *Service) ValidateTemplate(template model.Template, steps []model.Step) error {
	return model.ValidateTemplate(steps, template)
}

// CreateFromTemplate 基于模板登记协议，自动复用模板步骤并校验规则
func (service *Service) CreateFromTemplate(templateID, name, coordinator string, rules []model.Rule) (model.Protocol, error) {
	template, found := service.findTemplate(templateID)
	if !found {
		return model.Protocol{}, model.NotFound("template", templateID)
	}
	steps := templateSteps(template, DemoSteps())
	protocol := model.Protocol{
		ID: service.ids.NextProtocol(), Name: strings.TrimSpace(name), Objective: template.Goal,
		Steps: model.SortedSteps(steps), Template: template, Rules: rules,
		CreatedAt: service.now().UTC(), Revision: 1,
	}
	if err := model.ValidateProtocol(protocol); err != nil {
		return model.Protocol{}, err
	}
	service.store.SaveProtocol(protocol)
	return protocol, nil
}

func (service *Service) findTemplate(id string) (model.Template, bool) {
	for _, template := range service.templates {
		if template.ID == id {
			return template, true
		}
	}
	return model.Template{}, false
}

// templateSteps 从模板引用的步骤中筛选出对应步骤
func templateSteps(template model.Template, source []model.Step) []model.Step {
	picked := make([]model.Step, 0, len(template.StepIDs))
	for _, id := range template.StepIDs {
		if step, ok := model.StepByID(source, id); ok {
			picked = append(picked, step)
		}
	}
	return picked
}

func (service *Service) Create(name, objective string, steps []model.Step) (model.Protocol, error) {
	protocol := model.Protocol{
		ID: service.ids.NextProtocol(), Name: strings.TrimSpace(name), Objective: strings.TrimSpace(objective),
		Steps: model.SortedSteps(steps), CreatedAt: service.now().UTC(), Revision: 1,
	}
	if err := model.ValidateProtocol(protocol); err != nil {
		return model.Protocol{}, err
	}
	service.store.SaveProtocol(protocol)
	return protocol, nil
}

func (service *Service) Get(id string) (model.Protocol, error) {
	protocol, found := service.store.Protocol(id)
	if !found {
		return model.Protocol{}, model.NotFound("protocol", id)
	}
	return protocol, nil
}

// List 返回全部已登记协议，用于协议列表查询
func (service *Service) List() []model.Protocol {
	return service.store.Protocols()
}

// Describe 返回协议的可读描述，用于协议列表与报告展示
func (service *Service) Describe(id string) (string, error) {
	protocol, err := service.Get(id)
	if err != nil {
		return "", err
	}
	return Describe(protocol), nil
}

func (service *Service) Revise(id, objective string, steps []model.Step) (model.Protocol, error) {
	protocol, err := service.Get(id)
	if err != nil {
		return model.Protocol{}, err
	}
	protocol.Objective = strings.TrimSpace(objective)
	protocol.Steps = model.SortedSteps(steps)
	protocol.Revision++
	if err := model.ValidateProtocol(protocol); err != nil {
		return model.Protocol{}, err
	}
	service.store.SaveProtocol(protocol)
	return protocol, nil
}
