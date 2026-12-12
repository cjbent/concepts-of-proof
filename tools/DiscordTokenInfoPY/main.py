import sys
import webbrowser
import tkinter as tk
from tkinter import filedialog
from tkinter import messagebox

sys.dont_write_bytecode = True
from components.Discord import Discord
from components.Notify import Notify
from components.Save import Save


class GraphicalInterface(tk.Tk):
    def __init__(self) -> None:
        super().__init__()
        self.load_images()
        self.title("Discord Info Checker")
        self.geometry("900x600")
        self.resizable(False, False)
        self.save_as_method: str = "database"
        self._webhook_choice: bool = False
        self.gui()

    def gui(self) -> None:
        self.background = tk.Label(self, image=self.background_img)
        self.background.place(x=0, y=0, relwidth=1, relheight=1)

        """Information Half of the GUI
        Contains:
        - Username
        - Display Name Label
        - Email Address Label
        - Email Verified Label
        - Phone Number Label
        - Phone Verified Label
        - Nitro Subscription Label
        - Profile Picture Button
        """
        self.username_label = tk.Label(
            self, text="N/A", bg="#242428", fg="#fff", font=("Arial", 12)
        )
        self.username_label.place(x=192, y=132)

        self.display_name_label = tk.Label(
            self, text="N/A", bg="#242428", fg="#fff", font=("Arial", 12)
        )
        self.display_name_label.place(x=227, y=171)

        self.email_address_label = tk.Label(
            self, text="N/A", bg="#242428", fg="#fff", font=("Arial", 12)
        )
        self.email_address_label.place(x=233, y=210)

        self.email_verified_label = tk.Label(
            self, text="N/A", bg="#242428", fg="#fff", font=("Arial", 12)
        )
        self.email_verified_label.place(x=230, y=249)

        self.phone_number_label = tk.Label(
            self, text="N/A", bg="#242428", fg="#fff", font=("Arial", 12)
        )
        self.phone_number_label.place(x=239, y=288)

        self.phone_verified_label = tk.Label(
            self, text="N/A", bg="#242428", fg="#fff", font=("Arial", 12)
        )
        self.phone_verified_label.place(x=236, y=327)

        self.nitro_subscription_label = tk.Label(
            self, text="N/A", bg="#242428", fg="#fff", font=("Arial", 12)
        )
        self.nitro_subscription_label.place(x=274, y=366)

        self.profile_picture_btn = tk.Button(
            self,
            text="N/A",
            bg="#242428",
            border=0,
            fg="#ffffff",
            font=("Arial", 12),
            activebackground="#242428",
            command=lambda: self.profile_picture_btn_click(),
        )
        self.profile_picture_btn.place(x=282, y=442)

        """Configuration Half of the GUI
        Contains:
        - API Version Control
        - Output | Save As (db, txt)
        - Webhook Choice | Discord Notification
        - Webhook URL
        - Telegram Button
        - Discord button
        """
        self.api_version_input = tk.Entry(
            self, bg="#34343B", fg="#fff", border=0, font=("Arial", 12)
        )
        self.api_version_input.place(x=628, y=132, width=201)
        self.api_version_input.insert(0, "https://discord.com/api/v9")

        self.save_as_database_btn = tk.Button(
            self,
            image=self.checkbox_checked_img,
            bg="#242428",
            border=0,
            activebackground="#242428",
            command=lambda: self.save_as("database"),
        )
        self.save_as_database_btn.place(x=492, y=247)
        self.save_as_text_btn = tk.Button(
            self,
            image=self.checkbox_img,
            bg="#242428",
            border=0,
            activebackground="#242428",
            command=lambda: self.save_as("text"),
        )
        self.save_as_text_btn.place(x=621, y=247)

        self.webhook_choice = tk.Button(
            self,
            image=self.checkbox_img,
            bg="#242428",
            border=0,
            activebackground="#242428",
            command=lambda: self.set_webhook_choice(),
        )
        self.webhook_choice.place(x=667, y=306)

        self.webhook_input = tk.Entry(
            self, bg="#34343B", fg="#ffffff", border=0, font=("Arial", 12)
        )
        self.webhook_input.place(x=605, y=345, width=224)

        self.discord_btn = tk.Button(
            self,
            image=self.discord_img,
            bg="#242428",
            border=0,
            activebackground="#242428",
            command=lambda: webbrowser.open(
                "https://discord.com/users/1068288917784240209"
            ),
        )
        self.discord_btn.place(x=489, y=424)
        self.telegram_btn = tk.Button(
            self,
            image=self.telegram_img,
            bg="#242428",
            border=0,
            activebackground="#242428",
            command=lambda: webbrowser.open("https://t.me/ruivvs"),
        )
        self.telegram_btn.place(x=666, y=424)

        """Bottom GUI
        Contains:
        - Token Input
        - Lookup Button
        """
        self.token_input = tk.Entry(
            self, bg="#34343B", fg="#ffffff", border=0, font=("Arial", 12)
        )
        self.token_input.place(x=170, y=549, width=465)

        self.lookup_btn = tk.Button(
            self,
            image=self.lookup_img,
            bg="#242428",
            border=0,
            activebackground="#242428",
            command=lambda: self.lookup(),
        )
        self.lookup_btn.place(x=661, y=539)
        self.save_as("database")

    def lookup(self) -> None:
        save = Save(self.save_as_method)
        token = self.token_input.get().strip()
        api_version = self.api_version_input.get().strip()
        info = Discord(token, api_version).get_user_information()
        if "error" in info:
            messagebox.showerror("Error", info["error"])
        else:
            self.profile_picture_url = f'https://cdn.discordapp.com/avatars/{info["id"]}/{info["avatar"]}.webp?size=100'
            self.username_label.config(text=info["username"])
            self.display_name_label.config(text=info["global_name"])
            if info["email"]:
                self.email_address_label.config(text=info["email"], font=("Arial", 10))
            else:
                self.email_address_label.config(text="No Email")
            if info["verified"]:
                self.email_verified_label.config(text="Verified")
            else:
                self.email_verified_label.config(text="Unverified")
            if info["phone"]:
                self.phone_number_label.config(text=info["phone"])
            else:
                self.phone_number_label.config(text="No Phone Number")
            if info["mfa_enabled"]:
                self.phone_verified_label.config(text="Verified")
            else:
                self.phone_verified_label.config(text="Unverified")
            if info["premium_type"] == 0:
                self.nitro_subscription_label.config(text="No Nitro")
            elif info["premium_type"] == 1:
                self.nitro_subscription_label.config(text="Nitro Classic")
            elif info["premium_type"] == 2:
                self.nitro_subscription_label.config(text="Nitro")
            else:
                self.nitro_subscription_label.config(text="Unknown")
            self.profile_picture_btn.config(image=self.forward_img)
            if self.save_as_method == "database":
                resp = Save._to_db(
                    {
                        "token": token,
                        "username": info["username"],
                        "display_name": info["global_name"],
                        "email": info["email"],
                        "email_verified": info["verified"],
                        "phone_number": info["phone"],
                        "phone_verified": info["mfa_enabled"],
                        "nitro_subscription": info["premium_type"],
                        "profile_picture_url": f'https://cdn.discordapp.com/avatars/{info["id"]}/{info["avatar"]}.webp?size=100',
                    }
                )
                if "error" in resp:
                    messagebox.showerror("Error", f"Failed to save: {resp['error']}")
                else:
                    messagebox.showinfo("Success", "Token saved to database")
            elif self.save_as_method == "text":
                resp = Save._to_txt(
                    {
                        "token": token,
                        "username": info["username"],
                        "display_name": info["global_name"],
                        "email": info["email"],
                        "email_verified": info["verified"],
                        "phone_number": info["phone"],
                        "phone_verified": info["mfa_enabled"],
                        "nitro_subscription": info["premium_type"],
                        "profile_picture_url": f'https://cdn.discordapp.com/avatars/{info["id"]}/{info["avatar"]}.webp?size=100',
                    }
                )
                if "error" in resp:
                    messagebox.showerror("Error", f"Failed to save: {resp['error']}")
                else:
                    messagebox.showinfo("Success", "Token saved to text file")
            else:
                messagebox.showerror(
                    "Error", "Invalid save method | POSSIBLE INTERNAL ERROR"
                )
            if self._webhook_choice:
                if self.webhook_input.get().strip():
                    Notify(
                        self.webhook_input.get().strip(),
                        f"**Token:** ||```{token}```||\n**Username:** ```{info['username']}```\n**Display Name:** ```{info['global_name']}```\n**Email:** ```{info['email']}```\n**Email Verified:** ```{info['verified']}```\n**Phone Number:** ```{info['phone']}```\n**Phone Verified:** ```{info['mfa_enabled']}```\n**Nitro Subscription:** ```{info['premium_type']}```\n**Profile Picture URL: [Link]({self.profile_picture_url})**",
                    )
                else:
                    messagebox.showerror("Error", "Webhook URL is empty")

    def load_images(self) -> None:
        self.background_img = tk.PhotoImage(file="./Assets/Background.png")
        self.discord_img = tk.PhotoImage(file="./Assets/Discord Button.png")
        self.telegram_img = tk.PhotoImage(file="./Assets/Telegram Button.png")
        self.lookup_img = tk.PhotoImage(file="./Assets/Lookup Button.png")
        self.forward_img = tk.PhotoImage(file="./Assets/Forward Button.png")
        self.checkbox_img = tk.PhotoImage(file="./Assets/Checkbox.png")
        self.checkbox_checked_img = tk.PhotoImage(file="./Assets/Checkbox Checked.png")

    def set_webhook_choice(self) -> None:
        if self._webhook_choice:
            self._webhook_choice = False
            self.webhook_choice.config(image=self.checkbox_img)
        elif not self._webhook_choice:
            self._webhook_choice = True
            self.webhook_choice.config(image=self.checkbox_checked_img)
        else:
            messagebox.showerror("Error", "An internal error occured!")

    def save_as(self, method: str) -> None:
        if method not in ["database", "text"]:
            messagebox.showerror("Error", "Invalid save method")
        elif method == "database":
            if self.save_as_method == "database":
                pass
            else:
                self.save_as_method = "database"
                self.save_as_text_btn.config(image=self.checkbox_img)
                self.save_as_database_btn.config(image=self.checkbox_checked_img)
        elif method == "text":
            if self.save_as_method == "text":
                pass
            else:
                self.save_as_method = "text"
                self.save_as_database_btn.config(image=self.checkbox_img)
                self.save_as_text_btn.config(image=self.checkbox_checked_img)
        else:
            messagebox.showerror("Error", "An internal error occured!")

    def profile_picture_btn_click(self) -> None:
        if self.profile_picture_url:
            webbrowser.open(self.profile_picture_url)

    def run(self) -> None:
        self.mainloop()


if __name__ == "__main__":
    gui = GraphicalInterface()
    gui.run()
