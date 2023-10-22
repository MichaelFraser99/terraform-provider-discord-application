resource "discord-application_command" "poke" {
  application_id = var.application_id
  name = "poke"
  description = "a poke to the application"
  type = 1
  options = [
    {
      name = "user"
      description = "the user to poke"
      type = 3
      required = true
      choices = [
        {
          name = "user1"
          value = "1234567890"
        }
      ]
    },
    {
      name = "message"
      description = "the message to send"
      type = 3
      required = false
    }
  ]
}

resource "discord-application_command" "hello" {
  application_id = var.application_id
  name = "hello"
  description = "hello world"
  type = 1
}
