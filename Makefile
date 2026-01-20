.PHONY: all build-backend build-frontend

IMAGE_REPO ?= kubefence
TAG ?= latest

# Default target
all: build-backend build-frontend

build-backend:
	@echo "Building Backend Docker Image..."
	docker build -t $(IMAGE_REPO)/backend:$(TAG) -f backend/Dockerfile backend

build-frontend:
	@echo "Building Frontend Docker Image..."
	docker build -t $(IMAGE_REPO)/frontend:$(TAG) -f frontend/Dockerfile frontend
