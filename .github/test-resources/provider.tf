terraform {
  required_providers {
    discord-application = {
      source  = "MichaelFraser99/dev/discord-application"
      version = "0.0.0"
    }
  }
}

provider "discord-application" {
  token = var.bot_token
}