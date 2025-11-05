# Registry

You need to deploy this template to provide a private Docker Registry to push and store build artifact from the image builder.

Since for now there is no service that handle the creation of the function images, there is only a simple UI and the docker registry. When the building service is ready, this template should contains also the builder itself or even moved away from this folder.

To deploy this template:
```bash
docker compose create
docker compose up
```
