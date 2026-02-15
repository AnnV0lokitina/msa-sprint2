import express from 'express';

const app = express();
const port = Number(process.env.PORT) || 8080;
const enableFeatureX = process.env.ENABLE_FEATURE_X === 'true';

app.get('/ping', (_, res) => res.send('pong'));
app.get('/health', (_, res) => res.status(200).send('ok'));
app.get('/ready', (_, res) => res.status(200).send('ready'));

if (enableFeatureX) {
  app.get('/feature', (_, res) => res.send('Feature X is enabled!'));
}

app.listen(port, () => {
  console.log('Booking service ready at http://localhost:' + port);
});
