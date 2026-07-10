🏗️ Project Architecture

The project was built following single-responsibility principles, facilitating testing and maintenance:

    Controller: Responsible for the entry interface (HTTP), parameter validation, and client response.

    UseCase: The core layer where the application's business logic resides.

    Repository: The infrastructure layer that abstracts communication with PostgreSQL.

    Model: Data structure and response definitions.

🛠️ Features

The API provides the following endpoints for product management:

    GET /products: Lists all products registered in the database.

    GET /product/:productId: Fetches the details of a specific product by its ID, including data type validations.

    POST /product: Creates new products with JSON payload validation.
