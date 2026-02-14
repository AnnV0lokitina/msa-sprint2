import DataLoader from 'dataloader';
import { ApolloServer } from '@apollo/server';
import { startStandaloneServer } from '@apollo/server/standalone';
import { buildSubgraphSchema } from '@apollo/subgraph';
import gql from 'graphql-tag';
import fetch from 'node-fetch';

const HOTEL_MONOLITH_URL = process.env.HOTEL_MONOLITH_URL || 'http://localhost:8080';
const HOTELS_API = `${HOTEL_MONOLITH_URL.replace(/\/$/, '')}/api/hotels`;

async function fetchHotelById(id) {
  const res = await fetch(`${HOTELS_API}/${encodeURIComponent(id)}`, {
    headers: { Accept: 'application/json' },
  });
  if (!res.ok) {
    if (res.status === 404) return null;
    throw new Error(`Hotel API error: ${res.status} ${res.statusText}`);
  }
  return res.json();
}

function monolithHotelToGraphQL(h) {
  if (!h) return null;
  return {
    id: h.id,
    name: h.name ?? h.description ?? null,
    city: h.city ?? null,
    stars: h.rating != null ? Math.round(Number(h.rating)) : null,
    description: h.description ?? null,
    rating: h.rating != null ? Number(h.rating) : null,
    operational: h.operational ?? null,
    fullyBooked: h.fullyBooked ?? null,
  };
}

/** Батч-загрузка отелей по списку id (один вызов на тик, порядок результатов = порядок id). */
async function fetchHotelsByIds(ids) {
  const results = await Promise.all(ids.map((id) => fetchHotelById(id)));
  return results.map(monolithHotelToGraphQL);
}

function createHotelLoader() {
  return new DataLoader(fetchHotelsByIds, {
    cache: true,
  });
}

const typeDefs = gql`
  type Hotel @key(fields: "id") {
    id: ID!
    name: String
    city: String
    stars: Int
    description: String
    rating: Float
    operational: Boolean
    fullyBooked: Boolean
  }

  type Query {
    hotelsByIds(ids: [ID!]!): [Hotel]!
  }
`;

const resolvers = {
  Hotel: {
    __resolveReference: async (ref, { hotelLoader }) => {
      return hotelLoader.load(ref.id);
    },
  },
  Query: {
    hotelsByIds: async (_, { ids }, { hotelLoader }) => {
      const results = await hotelLoader.loadMany(ids);
      return results.map((r) => (r instanceof Error ? null : r));
    },
  },
};

const server = new ApolloServer({
  schema: buildSubgraphSchema([{ typeDefs, resolvers }]),
});

startStandaloneServer(server, {
  listen: { port: 4002 },
  context: async () => ({
    hotelLoader: createHotelLoader(),
  }),
}).then(() => {
  console.log('✅ Hotel subgraph ready at http://localhost:4002/');
  console.log('   Hotel monolith API:', HOTELS_API);
});
