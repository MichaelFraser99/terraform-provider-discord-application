terraform {
  required_providers {
    discord-application = {
      source  = "MichaelFraser99/dev/discord-application"
      version = "dev"
    }
  }
}

provider "discord-application" {
  token = var.bot_token
}