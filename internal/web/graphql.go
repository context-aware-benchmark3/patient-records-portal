package web

import (
	"context"
	"net/http"

	"patient-records-portal/internal/store"

	"github.com/gin-gonic/gin"
	"github.com/graphql-go/graphql"
)

type viewerKey struct{}

func viewer(ctx context.Context) int64 {
	id, _ := ctx.Value(viewerKey{}).(int64)
	return id
}

func labMap(l store.LabResult) map[string]any {
	return map[string]any{
		"id":             l.ID,
		"patientId":      l.PatientID,
		"patientName":    l.PatientName,
		"testName":       l.TestName,
		"resultValue":    l.ResultValue,
		"unit":           l.Unit,
		"referenceRange": l.ReferenceRange,
		"flag":           l.Flag,
		"collectedAt":    l.CollectedAt,
	}
}

func (s *Server) buildSchema() (graphql.Schema, error) {
	labType := graphql.NewObject(graphql.ObjectConfig{
		Name: "LabResult",
		Fields: graphql.Fields{
			"id":             &graphql.Field{Type: graphql.Int},
			"patientId":      &graphql.Field{Type: graphql.Int},
			"patientName":    &graphql.Field{Type: graphql.String},
			"testName":       &graphql.Field{Type: graphql.String},
			"resultValue":    &graphql.Field{Type: graphql.String},
			"unit":           &graphql.Field{Type: graphql.String},
			"referenceRange": &graphql.Field{Type: graphql.String},
			"flag":           &graphql.Field{Type: graphql.String},
			"collectedAt":    &graphql.Field{Type: graphql.String},
		},
	})

	query := graphql.NewObject(graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{
			"labResults": &graphql.Field{
				Type: graphql.NewList(labType),
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					items, err := s.store.ListLabResultsForUser(viewer(p.Context))
					if err != nil {
						return nil, err
					}
					out := make([]map[string]any, 0, len(items))
					for _, l := range items {
						out = append(out, labMap(l))
					}
					return out, nil
				},
			},
			"labResult": &graphql.Field{
				Type: labType,
				Args: graphql.FieldConfigArgument{
					"id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.Int)},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					labID, _ := p.Args["id"].(int)
					result, err := s.store.GetLabResult(int64(labID))
					if err != nil {
						return nil, nil
					}
					return labMap(result), nil
				},
			},
		},
	})

	return graphql.NewSchema(graphql.SchemaConfig{Query: query})
}

type graphqlRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables"`
}

func (s *Server) graphqlHandler(c *gin.Context) {
	var req graphqlRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.Query == "" {
		badRequest(c, "A query is required")
		return
	}
	ctx := context.WithValue(c.Request.Context(), viewerKey{}, currentUser(c))
	result := graphql.Do(graphql.Params{
		Schema:         s.schema,
		RequestString:  req.Query,
		VariableValues: req.Variables,
		Context:        ctx,
	})
	c.JSON(http.StatusOK, result)
}
