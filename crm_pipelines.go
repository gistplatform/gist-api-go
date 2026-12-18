package gist

import "context"

// PipelineParams are write attributes for Pipelines.Create and Update.
type PipelineParams struct {
	Name      string
	Stages    []map[string]any
	IsDefault any
	Extra     Extra
}

func crmPipelineBody(params PipelineParams) map[string]any {
	typed := make(map[string]any)
	crmAddString(typed, "name", params.Name)
	if params.Stages != nil {
		typed["stages"] = params.Stages
	}
	crmAddValue(typed, "is_default", params.IsDefault)
	return mergeExtra(params.Extra, typed, nil)
}

// List calls GET /pipelines and returns one Page of pipelines.
func (p *Pipelines) List(ctx context.Context) (*Page, error) {
	spec := requestSpec{method: "GET", path: "/pipelines"}
	return p.transport.listRequest(ctx, spec, "pipelines")
}

// Find calls GET /pipelines/:id and returns the unwrapped pipeline object.
func (p *Pipelines) Find(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/pipelines", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "GET", path: path}
	return p.transport.objectRequest(ctx, spec, "pipeline", true)
}

// Create calls POST /pipelines and returns the unwrapped pipeline object.
func (p *Pipelines) Create(ctx context.Context, params PipelineParams) (map[string]any, error) {
	return p.writeObject(ctx, "POST", "/pipelines", crmPipelineBody(params), "pipeline", true)
}

// Update calls PATCH /pipelines/:id and returns the unwrapped pipeline object.
func (p *Pipelines) Update(ctx context.Context, id any, params PipelineParams) (map[string]any, error) {
	path, err := requirePath("/pipelines", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	return p.writeObject(ctx, "PATCH", path, crmPipelineBody(params), "pipeline", true)
}

// Delete calls DELETE /pipelines/:id and returns the unwrapped pipeline object.
func (p *Pipelines) Delete(ctx context.Context, id any) (map[string]any, error) {
	path, err := requirePath("/pipelines", pathID{name: "id", value: id})
	if err != nil {
		return nil, err
	}
	spec := requestSpec{method: "DELETE", path: path}
	return p.transport.objectRequest(ctx, spec, "pipeline", true)
}
