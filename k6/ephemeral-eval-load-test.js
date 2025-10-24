import { check } from "k6";
import http from "k6/http";

export const options = {
  vus: 10,
  duration: "30s",
};

const simpleRule = {
  name: "Gold Team",
  graph: {
    condition: {
      attribute: "team",
      operation: "equals",
      testValue: "Gold Team",
    },
  },
};

const goldTeamData = {
  "username": "gold.user@email.com",
  "name": "Gold User",
  "team": "Gold Team",
};

export default async function () {
  const response = http.post(
    "http://localhost:9000/rules/evaluate",
    JSON.stringify({
      rules: [simpleRule],
      data: goldTeamData,
    }),
  );
  const data = await response.json();

  check({ response, results: data.results }, {
    "status is 200": ({ response }) => response.status === 200,
    "one result": ({ results }) => results.length === 1,
    "result is true": ({ results }) => results[0].passed === true,
  });
}
