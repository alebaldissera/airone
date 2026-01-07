# Persistency

You need to deploy this template to provide persistency to the controller.

The persistency is provided by a [SurrealBD](https://surrealdb.com/), a multi model database.

This is a sample template and it is not meant to be used in a production environment.

To deploy this template:
```bash
docker compose create
docker compose up
```

## Setup Surrealist

Create a new connection with the following parameters:

- Remote address
    - Protocol: `WS`
    - Address: `localhost:8080`
- Authentication: `Root`
    - Username: `airone`
    - Password: `airone`
