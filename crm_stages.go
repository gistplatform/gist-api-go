package gist

import "context"

// StageParams are write attributes for Stages.Create and Update.
type StageParams struct {
	Name        string
	Probability any
	Position    any
	Extra       Extra
}

func crmStageBody(params StageParams) map[string]any {
	typed := make(map[string]any)
	crmAddString(typed, "name", params.Name)
	crmAddValue(typed, "probability", params.Probability)
	crmAddValue(typed, "position", params.Position)
	return mergeExtra(params.Extra, typed, nil)
}

func crmStagesPath(pipelineID any) (string, error) {
	path, err := requirePath("/pipelines", pathID{name: "pipeline_id", value: pipelineID})
	if err != nil {
		return "", err
	}
	return path + "/stages", nil
}

func crmStagePath(pipelineID, id any) (string, error) {
	stagesPath, err := crmStagesPath(pipelineID)
	if err != nil {
		return "", err
	}
	return requirePath(stagesPath, pathID{name: "id", value: id})
}

// List calls GET /pipelines/:pipeline_id/stages and returns one Page.
func (s *Stages) List(ctx context.Context, pipelineID any) (*Page, error) {
	path, err := crmStagesPath(pipelineID)
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return s.transport.listRequest(ctx, spec, "stages")
}

// Find calls GET /pipelines/:pipeline_id/stages/:id and unwraps stage.
func (s *Stages) Find(ctx context.Context, pipelineID, id any) (map[string]any, error) {
	path, err := crmStagePath(pipelineID, id)
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return s.transport.objectRequest(ctx, spec, "stage", true)
}

// Create calls POST /pipelines/:pipeline_id/stages and unwraps stage.
func (s *Stages) Create(ctx context.Context, pipelineID any, params StageParams) (map[string]any, error) {
	path, err := crmStagesPath(pipelineID)
	if err != nil {
		return nil, err
	}
	return s.writeObject(ctx, "POST", path, crmStageBody(params), "stage", true)
}

// Update calls PATCH /pipelines/:pipeline_id/stages/:id and unwraps stage.
func (s *Stages) Update(ctx context.Context, pipelineID, id any, params StageParams) (map[string]any, error) {
	path, err := crmStagePath(pipelineID, id)
	if err != nil {
		return nil, err
	}
	return s.writeObject(ctx, "PATCH", path, crmStageBody(params), "stage", true)
}

// Delete calls DELETE /pipelines/:pipeline_id/stages/:id and unwraps stage.
func (s *Stages) Delete(ctx context.Context, pipelineID, id any) (map[string]any, error) {
	path, err := crmStagePath(pipelineID, id)
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "DELETE", path: path}
	return s.transport.objectRequest(ctx, spec, "stage", true)
}
