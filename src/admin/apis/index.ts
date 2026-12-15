import { GenresApis } from "./cores/genres.apis";
import { UserApis } from "./cores/users.apis";
import { MoviesApis } from "./cores/movies.apis";
import { BookingApis } from "./cores/bookings.apis";
import { PaymentsApis } from "./cores/payments.apis";
import { FestivalApis } from "./cores/festivals.apis";
import { NewsApis } from "./cores/news.apis";
import { PromotionApis } from "./cores/promotions.apis";
import { CinemaApis, TheaterApis } from "./cores/cinemas.apis";
import { ScreenApis } from "./cores/screens.apis";
import { ScreenSeatApis } from "./cores/screen-seats.apis";
import { PriceTicketApis } from "./cores/price-tickets.apis";
import { AuthApis } from "./cores/auth.apis";
import { DashboardApis } from "./cores/dashboard.apis";
import { DirectorsApis } from "./cores/directors.apis";
import { ActorsApis } from "./cores/actors.apis";
import { CombosApis } from "./cores/combos.apis";
import { RefundsApis } from "./cores/refunds.apis";
import { LoyaltyApis } from "./cores/loyalty.apis";

export const AdminApis = {
    dashboard: DashboardApis,
    auth: AuthApis,
    user: UserApis,
    genres: GenresApis,
    movies: MoviesApis,
    directors: DirectorsApis,
    actors: ActorsApis,
    bookings: BookingApis,
    payments: PaymentsApis,
    festivals: FestivalApis,
    news: NewsApis,
    promotions: PromotionApis,
    cinemas: CinemaApis,
    theaters: TheaterApis,
    screens: ScreenApis,
    screenSeats: ScreenSeatApis,
    priceTickets: PriceTicketApis,
    combos: CombosApis,
    refunds: RefundsApis,
    loyalty: LoyaltyApis,
};
