import { GenresApis } from "./cores/genres.apis";
import { UserApis } from "./cores/users.apis";
import { MoviesApis } from "./cores/movies.apis";
import { BookingApis } from "./cores/bookings.apis";
import { PaymentsApis } from "./cores/payments.apis";
import { TMDBSearchApis } from "./cores/tmdb-search.apis";

export const AdminApis = {
    user: UserApis,
    genres: GenresApis,
    movies: MoviesApis,
    bookings: BookingApis,
    payments: PaymentsApis,
    tmdbSearch: TMDBSearchApis,
}
