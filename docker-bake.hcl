group "default" {
  targets = ["bilagsapparat"]
}

target "bilagsapparat" {
  context    = "."
  dockerfile = "Dockerfile"
  platforms  = ["linux/amd64", "linux/arm64"]

  labels = {
    "org.opencontainers.image.url" = "https://github.com/potibm/bilagsapparat"
    "org.opencontainers.image.source" = "https://github.com/potibm/bilagsapparat"
    "org.opencontainers.image.documentation" = "https://github.com/potibm/bilagsapparat/tree/main/docs"
    "org.opencontainers.image.authors" = "potibm"
  }
  
  annotations = [
    "index,manifest:org.opencontainers.image.title=Bilagsapparat",
    "index,manifest:org.opencontainers.image.description=Go/Gin/SQLite backend with a React/Tailwind admin UI.",
    "index,manifest:org.opencontainers.image.url=https://github.com/potibm/bilagsapparat",
    "index,manifest:org.opencontainers.image.source=https://github.com/potibm/bilagsapparat",
    "index,manifest:org.opencontainers.image.documentation=https://github.com/potibm/bilagsapparat/tree/main/docs",
    "index,manifest:org.opencontainers.image.licenses=MIT",
    "index,manifest:org.opencontainers.image.authors=potibm"
  ]
}
