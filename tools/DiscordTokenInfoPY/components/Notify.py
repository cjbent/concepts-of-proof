from discord import Embed, SyncWebhook
from datetime import datetime

class Notify:
    def __init__(self, webhook_url: str, message: str) -> None:
        try:
            # Initialize webhook
            self.webhook = SyncWebhook.from_url(webhook_url)
            self.username = "Information Checker"
            self.avatar_url = 'https://i.pinimg.com/736x/93/e1/d6/93e1d695a5f831cf205e0c54cc71b09d.jpg'
            self.message = message
            
            # Create embed
            self.webhook_embed = Embed(
                title=self.username,
                description=self.message,
                color=0x000001
            )
            self.webhook_embed.timestamp = datetime.now()
            self.webhook_embed.set_footer(text="Made by @Sacrifice")
            
            # Send the embed message
            self.webhook.send(
                embed=self.webhook_embed,
                username=self.username,
                avatar_url=self.avatar_url
            )
        
        except Exception as e:
            print(f"Error sending message to Discord webhook: {e}")
