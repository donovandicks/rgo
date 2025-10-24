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

export async function setup() {
  const response = http.post(
    "http://localhost:9000/rules/",
    JSON.stringify({ rule: simpleRule }),
  );
  const data = await response.json();

  check({ response, data }, {
    "status is 201": ({ response }) => response.status === 201,
    "id is not empty": ({ data }) => data.id && data.id !== "",
  });
  return data;
}

export default async function ({ id }) {
  const response = http.post(
    `http://localhost:9000/rules/${id}/evaluate`,
    JSON.stringify({
      data: goldTeamData,
    }),
  );
  const data = await response.json();

  check({ response, result: data.result }, {
    "status is 200": ({ response }) => response.status === 200,
    "result is true": ({ result }) => result.passed === true,
  });
}

export async function teardown({ id }) {
  const response = http.del(
    `http://localhost:9000/rules/${id}?permanent=true`,
  );
  const data = await response.json();

  check({ response, result: data.result }, {
    "status is 200": response.status === 200,
    "result is disabled": data.disabled === true,
  });
}
