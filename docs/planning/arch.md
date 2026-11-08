

# Waterman API Architecture

#### Author: Sebastian Rengel Claros

## Overall Architecture

The API follows a Simple Onion Architecture, with 4 layers and the following folder structure:
```
.
├── db
│   └── migrations
└── internals
    ├── application
    │   ├── dtos
    │   ├── mappers
    │   └── services
    ├── domain
    │   ├── enums
    │   ├── models
    │   │   ├── auth
    │   │   ├── classifier
    │   │   ├── researchs
    │   │   └── waterbodies
    │   ├── repositories
    │   └── utils
    │       └── wrappers
    ├── infrastructure
    │   ├── repositories
    │   └── services
    └── presentation
        ├── api_routes
        └── controllers
```

In this structure and architecture, we separate the application in 4 layers:
- Domain: Pure Business Logic, focused on defining entities and contracts
- Infrastructure: Implements the repositories defined in the Domain layer and integrates with external systems or components (Databases, other APIs or Services).
- Application: Represents the actions available for the user in the system, in this project, those actions/use cases are implemented through services, which composite using the contracts defined in the Domain layer. Here, besides the implementation of services for serving the user with actions, we also define DTOs and Mappers to map between domain entities and simple transmission objects to be exposed.
- Presentation: Here, we define everything related to what the user has actual contact with (e.g Controllers, endpoints, middlewares, etc). In the controllers folder we define the controllers (which in Gin are actually routerGroups) and in the api_routes folder, we setup all those controllers to work with the gin.Engine object.

## API Response Guidelines
This API shall follow a standard for API Responses, which are defined by the objects inside the `internals/domain/models/utils/wrappers` folder:
- `BaseResult[T any] ` which is the wrapper every endpoint returning a single object should return
- `PagedResult[T any]` which is the wrapper every endpoint returning multiple objects (pagination) should return
- `SearchQuery` which is the wrapper for when an endpoint implements a Search Functionality with pagination

## Controller example

```golang
type MediaController struct {
	mediaService services.IMediaFileService
}

func NewMediaController(mediaService services.IMediaFileService) *MediaController {
	return &MediaController{
		mediaService: mediaService,
	}
}

func (c *MediaController) RegisterRoutes(g *gin.RouterGroup) {
	g.POST("/media", c.Upload)
	g.GET("/media/:id", c.ServeFile)
	g.GET("/media", c.List)
	g.DELETE("/media/:id", c.Delete)
}

// POST /api/v1/media

// Upload godoc
// @Summary 	Upload a media file
// @Description  Uploads a media file to the server and returns its metadata.
// @Tags 		Media
// @Accept 		multipart/form-data
// @Produce 	json
// @Param 		file formData file true "Media file to upload"
// @Success 	201 {object} wrappers.BaseResult[dtos.UploadMediaResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/media [post]
func (c *MediaController) Upload(ctx *gin.Context) {
	fileHeader, err := ctx.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("Missing 'file' field in form data"))
		return
	}

	fileStream, err := fileHeader.Open()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, wrappers.NewErrorBaseResult[any]("Failed to open file stream"))
		return
	}
	defer fileStream.Close()

	result := c.mediaService.Upload(fileStream, fileHeader.Filename, fileHeader.Header.Get("Content-Type"), fileHeader.Size)
	if !result.Success {
		ctx.JSON(http.StatusInternalServerError, result)
		return
	}

	ctx.JSON(http.StatusCreated, result)

    ...
```

### Wiring in api_routes
When we add a new controller, we register it in the api_routes
```golang
func RegisterControllers(r *gin.Engine,
	mediaController *controllers.MediaController,
) {
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	api := r.Group("/api/v1")
	mediaController.RegisterRoutes(api)

}
```

## Dependency Injection
Dependency Injection is applied in this project, so we use the main.go as a central dependency creation hub and therefore use it for injecting the necessary dependencies to whatever service/repository might need it.

## Media Gateway Service
In this project, the Waterbody entity might have several images attached. Media files (photos, documents, etc) are not stored in this service but rather in the Media-Gateway-Service. The entities in this APi that use media files will store the IDs of the mediafiles objects handled by the Media-Gateway-Service

