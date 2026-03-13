import * as restate from "@restatedev/restate-sdk";
import { echoService, productInformationWorkflow } from "./src/services";

restate
  .serve({
    port: 8081,
    services: [echoService, productInformationWorkflow],
  })
  .then((r) => {});
