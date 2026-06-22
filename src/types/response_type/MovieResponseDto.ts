import type { MovieStatus } from "../enum_type/MovieStatus";

// dung` cho ca? reponse va` post + put movie

export interface MovieResponseDTO {
  id: number;
  title: string;
  description: string;
  durationMinutes: number;
  releaseDate: string;
  endDate: string;
  ageLimit: number;
  posterUrl: string;
  trailerUrl: string;
  status: MovieStatus;
  country: string;
  createdAt?: string;
  updatedAt?: string;
  directorName: string;
  genreNames: string[];
  actorNames: string[];
}
