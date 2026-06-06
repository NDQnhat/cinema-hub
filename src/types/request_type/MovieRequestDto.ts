import type { MovieStatus } from "../enum_type/MovieStatus";

export interface MovieRequestDTO {
  title: string;
  description: string;
  durationMinutes: number;
  releaseDate: string;
  ageLimit: number;
  posterUrl: string;
  trailerUrl: string;
  status: MovieStatus;
  country: string;
  directorId: number;
  genreIds: number[];
  actorIds: number[];
}
