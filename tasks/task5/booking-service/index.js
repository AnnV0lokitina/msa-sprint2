import express from 'express';

const app = express();
const port = Number(process.env.PORT) || 8080;
const enableFeatureX = process.env.ENABLE_FEATURE_X === 'true';
const version = process.env.SERVICE_VERSION || 'v1';
const isV2 = version === 'v2';

app.get('/ping', (_, res) => res.send('pong'));
app.get('/version', (_, res) => res.send(version));
app.get('/health', (_, res) => res.status(200).send('ok'));
app.get('/ready', (_, res) => res.status(200).send('ready'));

// v1: /feature только при ENABLE_FEATURE_X=true. v2: ещё при заголовке X-Feature-Enabled: true
function featureEnabled(req) {
  if (enableFeatureX) return true;
  if (isV2 && req.get('X-Feature-Enabled') === 'true') return true;
  return false;
}

if (isV2) {
  // v2: маршрут /feature всегда есть, ответ зависит от флага или заголовка
  app.get('/feature', (req, res) => {
    if (featureEnabled(req)) {
      return res.send('Feature X is enabled! (v2, header or env)');
    }
    res.status(404).send('Feature X is disabled. Send X-Feature-Enabled: true to enable.');
  });
} else if (enableFeatureX) {
  app.get('/feature', (_, res) => res.send('Feature X is enabled!'));
}

app.listen(port, () => {
  console.log('Booking service ' + version + ' ready at http://localhost:' + port);
});
