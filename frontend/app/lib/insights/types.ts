export type Insight = {
  id: string;
  content: string;
  createdAt: string;
  updatedAt: string;
  similarity?: number;
  // TODO: Include when authn/z is implemented
  // createdBy: string;
};
