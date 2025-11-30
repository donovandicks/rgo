import type { Insight } from "./types.ts";

export async function listInsights(query?: string): Promise<Insight[]> {
  let endpoint = "/api/insights";
  if (query) {
    endpoint += `?query=${query}`;
  }

  const response = await fetch(endpoint);
  return (await response.json() as { insights: Insight[] }).insights;
}
