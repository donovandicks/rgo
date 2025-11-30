import type { Insight } from "./types.ts";

export async function listInsights(): Promise<Insight[]> {
  const response = await fetch("/api/insights/");
  return (await response.json() as { insights: Insight[] }).insights;
}

