import path from 'path';
import { fileURLToPath } from 'url';
import * as grpc from '@grpc/grpc-js';
import * as protoLoader from '@grpc/proto-loader';
import { ApolloServer } from '@apollo/server';
import { startStandaloneServer } from '@apollo/server/standalone';
import { buildSubgraphSchema } from '@apollo/subgraph';
import gql from 'graphql-tag';

const __dirname = path.dirname(fileURLToPath(import.meta.url));

const PROTO_PATH = path.join(__dirname, 'proto', 'booking.proto');
const packageDefinition = protoLoader.loadSync(PROTO_PATH, {
  keepCase: true,
  longs: String,
  enums: String,
  defaults: true,
  oneofs: true,
});
const bookingProto = grpc.loadPackageDefinition(packageDefinition).booking;

const grpcHost = process.env.BOOKING_GRPC_HOST || 'localhost';
const grpcPort = process.env.BOOKING_GRPC_PORT || '9091';
const grpcAddress = `${grpcHost}:${grpcPort}`;

function getBookingServiceClient() {
  return new bookingProto.BookingService(grpcAddress, grpc.credentials.createInsecure());
}

/** ACL: текущий пользователь из заголовка (например x-user-id) — может видеть только свои бронирования */
function getCurrentUserId(req) {
  return req?.headers?.['x-user-id'] ?? req?.headers?.['X-User-Id'] ?? null;
}

function listBookingsByUserId(userId) {
  return new Promise((resolve, reject) => {
    const client = getBookingServiceClient();
    client.ListBookings({ user_id: userId }, (err, response) => {
      if (err) {
        reject(err);
        return;
      }
      resolve(response?.bookings ?? []);
    });
  });
}

function grpcBookingToGraphQL(b) {
  if (!b) return null;
  return {
    id: b.id,
    userId: b.user_id,
    hotelId: b.hotel_id,
    promoCode: b.promo_code || null,
    discountPercent: b.discount_percent != null ? Number(b.discount_percent) : null,
  };
}

const typeDefs = gql`
  type Booking @key(fields: "id") {
    id: ID!
    userId: String!
    hotelId: String!
    promoCode: String
    discountPercent: Float
    hotel: Hotel
  }

  type Hotel @key(fields: "id") {
    id: ID!
  }

  type Query {
    bookingsByUser(userId: String!): [Booking]
  }
`;

const resolvers = {
  Query: {
    bookingsByUser: async (_, { userId }, { req }) => {
      const currentUserId = getCurrentUserId(req);
      if (!currentUserId) {
        throw new Error('Unauthorized: x-user-id header required');
      }
      if (currentUserId !== userId) {
        throw new Error('Deny');
      }
      const bookings = await listBookingsByUserId(userId);
      return bookings.map(grpcBookingToGraphQL);
    },
  },
  Booking: {
    __resolveReference(booking) {
      return booking;
    },
    hotel(booking) {
      return { __typename: 'Hotel', id: booking.hotelId };
    },
  },
};

const server = new ApolloServer({
  schema: buildSubgraphSchema([{ typeDefs, resolvers }]),
});

startStandaloneServer(server, {
  listen: { port: 4001 },
  context: async ({ req }) => ({ req }),
}).then(() => {
  console.log('✅ Booking subgraph ready at http://localhost:4001/');
  console.log('   gRPC booking-service:', grpcAddress);
});
