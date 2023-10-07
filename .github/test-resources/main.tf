resource "discord-application_command" "poke" {
  application_id = var.application_id
  name = "poke"
  description = "a poke to the application"
  type = 1
}