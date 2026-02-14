/**
 * Apollo Gateway:
 * - Агрегирует схемы подграфов booking, hotel, promocode в единую федеративную схему.
 * - Проксирует запросы к подграфам и пробрасывает заголовок x-user-id (и другие) в подграфы.
 */
import { ApolloServer } from '@apollo/server';
import { startStandaloneServer } from '@apollo/server/standalone';
import { ApolloGateway, RemoteGraphQLDataSource } from '@apollo/gateway';

/** Пробрасывает заголовки входящего запроса (x-user-id и др.) в запросы к подграфам. */
class HeaderForwardingDataSource extends RemoteGraphQLDataSource {
  willSendRequest({ request, context }) {
    const req = context?.req;
    if (req?.headers) {
      const toForward = ['x-user-id', 'X-User-Id'];
      for (const name of toForward) {
        const value = req.headers[name];
        if (value) request.http?.headers?.set(name, value);
      }
    }
  }
}

const gateway = new ApolloGateway({
  serviceList: [
    { name: 'booking', url: 'http://booking-subgraph:4001' },
    { name: 'hotel', url: 'http://hotel-subgraph:4002' },
    { name: 'promocode', url: 'http://promocode-subgraph:4003' },
  ],
  buildService({ name, url }) {
    return new HeaderForwardingDataSource({ url });
  },
});

const server = new ApolloServer({ gateway, subscriptions: false });

startStandaloneServer(server, {
  listen: { port: 4000 },
  context: async ({ req }) => ({ req }),
}).then(({ url }) => {
  console.log(`🚀 Gateway ready at ${url}`);
});
