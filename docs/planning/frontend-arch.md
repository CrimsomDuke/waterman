

# Waterman Admin Frontend architecture

```txt
├───lib
│   ├───api
│   ├───assets
│   ├───dtos
│   ├───repositories
│   ├───services
│   └───utils
│       └───wrappers
└───routes
    ├───admin
    ├───auth
    └───technician
```

The frontend architecture is dead simple.
The routes folder contains three main routes: admin, auth, and technician.

Whenever a user is authenticated, the app will check the user's role and redirect them to the appropriate route.

In the lib folder, we have the following subfolders and their responsibilities:
- **api**: This folder contains the API service that handles all the HTTP requests to the backend. It is responsible for making API calls and returning the data to the frontend.
- **assets**: This folder contains all the static assets used in the frontend, such as images, fonts, and stylesheets.
- **dtos**: This folder contains the Data Transfer Objects (DTOs) used to define the structure of the data being sent and received from the backend. DTOs help ensure that the data is consistent and properly formatted.
- **repositories**: This folder contains the repository classes that handle data persistence and retrieval.
- **services**: This folder contains the service classes that encapsulate the business logic of the application. Services are responsible for processing data, performing calculations, and coordinating between different parts of the application or managing media files (like consulting the MGS service for media files).
- **utils**: This folder contains utility functions and helper classes that are used throughout the application. The wrappers subfolder contains wrapper classes that are the wrapper models used by the backend APIs contracts.