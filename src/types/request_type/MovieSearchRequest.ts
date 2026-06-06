export interface MovieSearchRequest {
  keyword?: string;
  genreId?: number;
  country?: string;
  year?: number;
  page?: number;
  size?: number; 
}
