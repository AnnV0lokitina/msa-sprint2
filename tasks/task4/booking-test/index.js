import express from 'express';

const app = express();
const port = Number(process.env.PORT) || 8080;

// DNS name booking-service — Service Discovery внутри кластера (тот же namespace)
const BOOKING_SERVICE_URL = process.env.BOOKING_SERVICE_URL || 'http://booking-service/ping';

app.get('/ping', (_, res) => res.send('pong'));

// Проверка доступности booking-service через DNS из этого пода
app.get('/check-dns', async (_, res) => {
  try {
    const response = await fetch(BOOKING_SERVICE_URL);
    const text = await response.text();
    if (!response.ok) {
      res.status(502).send(`booking-service error: ${response.status} ${text}`);
      return;
    }
    res.send(text);
  } catch (err) {
    res.status(502).send(`booking-service unreachable: ${err.message}`);
  }
});

app.listen(port, () => {
  console.log('Ping service listening on port', port);
});
