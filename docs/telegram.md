# Telegram

Both parts are optional and separate: a bot reminds you about interviews and other actions, and your own account posts
resumes to chats on a schedule. The settings go to `tracker.env` in the folder of the tracker (without Docker: to the
environment variables of the same names); after a change run `docker compose up -d` there.

## Reminders

1. In Telegram, create a bot with [@BotFather](https://t.me/BotFather) and copy its token.
2. Put the token into `TRACKER_TELEGRAM_BOT_TOKEN` and restart the tracker.
3. Send your bot `/start`: a bot cannot write first.
4. Find out your chat id, for example from [@userinfobot](https://t.me/userinfobot), and enter it in the tracker:
   «Настройки» → «Уведомления» → «Chat ID». The button there sends a test message.

One bot serves every account of the tracker; each account has its own chat id. The same bot also reports on mailings.

## Mailings

Mailings post from your own Telegram account, because a bot cannot post to other people's chats.

1. Sign in at [my.telegram.org](https://my.telegram.org), open «API development tools» and create an application.
2. Put its `api_id` and `api_hash` into `TRACKER_TELEGRAM_API_ID` and `TRACKER_TELEGRAM_API_HASH` and restart the
   tracker.
3. Sign in to Telegram for your tracker account; the command asks for the phone, the code and the two-step password:

   ```sh
   ./tracker telegram login you@example.com
   ```

`./tracker telegram logout you@example.com` ends that session.

The session is kept in `data/` and gives full access to the Telegram account: protect the folder and its backups.
Telegram limits accounts that post often or to chats where it is unwelcome, up to a ban; follow the rules of each chat.
