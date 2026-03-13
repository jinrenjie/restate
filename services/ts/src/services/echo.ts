import * as restate from "@restatedev/restate-sdk";
import { RestatePromise } from "@restatedev/restate-sdk";
import z from "zod";

export const echoService = restate.service({
  name: "EchoService",
  options: {
    retryPolicy: {
      initialInterval: { seconds: 5 },
      maxInterval: { seconds: 30 },
      maxAttempts: 5,
      onMaxAttempts: "pause",
      exponentiationFactor: 2,
    },
    abortTimeout: { minutes: 15 },
    inactivityTimeout: { minutes: 15 },
    idempotencyRetention: { minutes: 1 },
    journalRetention: { minutes: 1 },
    ingressPrivate: false,
  },
  handlers: {
    greet: restate.handlers.handler(
      {
        input: restate.serde.schema(
          z.object({
            greeting: z.string(),
          }),
        ),
        output: restate.serde.schema(
          z.object({
            id: z.string(),
            greeting: z.string(),
            response: z.string(),
          }),
        ),
      },
      async (ctx: restate.Context, { greeting }) => {
        const uuid = ctx.rand.uuidv4();
        return {
          id: uuid,
          greeting: greeting,
          response: "Hi there!",
        };
      },
    ),
    random: restate.handlers.handler(
      {
        retryPolicy: {
          initialInterval: { seconds: 1 },
          maxInterval: { seconds: 30 },
          maxAttempts: 10,
          onMaxAttempts: "pause",
        },
        abortTimeout: { minutes: 15 },
        inactivityTimeout: { minutes: 15 },
        idempotencyRetention: { days: 3 },
        journalRetention: { days: 7 },
        ingressPrivate: false,
      },
      async (ctx: restate.Context) => {
        const number = Math.random();
        if (number < 0.5) {
          ctx.console.info(`The random number is ${number}`);
          throw new Error("Service Error");
        }
        return {
          number: ctx.rand.random(),
        };
      },
    ),
    parallelizing: restate.handlers.handler(
      {
        retryPolicy: {
          initialInterval: { seconds: 1 },
          maxInterval: { seconds: 30 },
          maxAttempts: 10,
          onMaxAttempts: "pause",
        },
        abortTimeout: { minutes: 15 },
        inactivityTimeout: { minutes: 15 },
        idempotencyRetention: { days: 3 },
        journalRetention: { days: 7 },
        ingressPrivate: false,
      },
      async (ctx: restate.Context) => {
        const callA = ctx.run("request-A", async () => {
          ctx.console.info("The request-A is started!");
          const resA = await fetch("http://localhost:3000/api/sleep");
          ctx.console.info("The request-A is successfully!", resA);
          return resA;
        });
        const callB = ctx.run("request-B", async () => {
          ctx.console.info("The request-B is started!");
          const resB = await fetch("http://localhost:3000/api/sleep");
          ctx.console.info("The request-B is successfully!", resB);
          return resB;
        });

        const [resultA, resultB] = await RestatePromise.all([callA, callB]);

        ctx.console.info("The invocation is completed!", resultA, resultB);
      },
    ),
  },
});
