terraform {
  required_providers {
    discord-application = {
      source = "MichaelFraser99/discord-application"
      version = "0.1.2"
    }
  }
}

provider "discord-application" {
  token = var.bot_token
}