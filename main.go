package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"mcp-service/config"
	"mcp-service/model"
	"mcp-service/service"
	"os"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	db := config.ConnectDatabase()
	mcpServer := server.NewMCPServer("researcher", "1.0.0")
	toolSearch := mcp.Tool{
		Name:        "buscar_papers_openalex",
		Description: "Busca papers académicos en OpenAlex. Úsala primero para encontrar literatura.",
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"tema": map[string]interface{}{
					"type":        "string",
					"description": "El tema a buscar en inglés",
				},
			},
			Required: []string{"tema"},
		},
	}
	toolSave := mcp.Tool{
		Name:        "guardar_extraccion_paper",
		Description: "Guarda los metadatos y conclusiones de un paper académico en la base de datos local.",
		InputSchema: mcp.ToolInputSchema{
			Type: "object",
			Properties: map[string]interface{}{
				"doi_url": map[string]interface{}{
					"type":        "string",
					"description": "El enlace DOI único del artículo",
				},
				"title": map[string]interface{}{
					"type":        "string",
					"description": "Título del paper",
				},
				"publication_year": map[string]interface{}{
					"type":        "integer",
					"description": "Año de publicación (ej. 2023)",
				},
				"citations": map[string]interface{}{
					"type":        "integer",
					"description": "Cantidad de citas recibidas",
				},
				"publication_type": map[string]interface{}{
					"type":        "string",
					"description": "Tipo de publicación (Journal, Conference, etc.)",
				},
				"architectural_approach": map[string]interface{}{
					"type":        "string",
					"description": "Clasificación de arquitectura (ej. Microservicios, API, Monolito)",
				},
				"suitability": map[string]interface{}{
					"type":        "string",
					"description": "Resumen de la conclusión sobre idoneidad",
				},
				"keywords": map[string]interface{}{
					"type": "array",
					"items": map[string]interface{}{
						"type": "string",
					},
					"description": "Lista de palabras clave extraídas del paper",
				},
			},
			Required: []string{
				"doi_url", "title", "publication_year", "citations",
				"publication_type", "architectural_approach", "suitability", "keywords",
			},
		},
	}
	mcpServer.AddTool(toolSave, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		jsonData, err := json.Marshal(request.Params.Arguments)
		if err != nil {
			return mcp.NewToolResultError("Fallo al procesar argumentos"), nil
		}

		var paper model.ExtractionPaper
		if err := json.Unmarshal(jsonData, &paper); err != nil {
			return mcp.NewToolResultError("El LLM envió parámetros inválidos"), nil
		}
		err = service.SavePaper(db, paper)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Error en BD: %v", err)), nil
		}

		message := fmt.Sprintf("Paper '%s' guardado exitosamente con %d keywords.", paper.Title, len(paper.Keywords))
		return mcp.NewToolResultText(message), nil
	})
	mcpServer.AddTool(toolSearch, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]interface{})
		if !ok {
			return mcp.NewToolResultError("Argumentos inválidos"), nil
		}
		tema, ok := args["tema"].(string)
		if !ok {
			return mcp.NewToolResultError("El parámetro 'tema' debe ser un string"), nil
		}
		result, err := model.SearchOpenAlex(tema)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Error buscando: %v", err)), nil
		}

		return mcp.NewToolResultText(result), nil
	})
	log.SetOutput(os.Stderr)
	log.Println("Servidor MCP iniciado y esperando peticiones...")
	if err := server.ServeStdio(mcpServer); err != nil {
		log.Fatalf("Error en el servidor: %v", err)
	}

}
