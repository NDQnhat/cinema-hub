const fakeMovies = [
  { id: "1", title: "Avengers: Endgame", description: "Siêu anh hùng tập hợp", author: "Anthony Russo", image: "https://image.tmdb.org/t/p/original/q6725aR8Zs4DwGMX0ZFI5YojH8p.jpg", trailer: "", duration: 181, releaseDate: "2025-05-01", rating: 8.5, status: "NOW_SHOWING", country: "US", createdAt: "2025-01-01", updatedAt: "2025-01-01" },
  { id: "2", title: "The Batman", description: "Batman chiến đấu chống tội phạm", author: "Matt Reeves", image: "https://image.tmdb.org/t/p/original/74xTEgt7R36Fpooo50r9T25onhq.jpg", trailer: "", duration: 176, releaseDate: "2025-05-05", rating: 7.8, status: "NOW_SHOWING", country: "US", createdAt: "2025-01-01", updatedAt: "2025-01-01" },
  { id: "3", title: "Spider-Man: No Way Home", description: "Người nhện đa vũ trụ", author: "Jon Watts", image: "https://image.tmdb.org/t/p/original/1g0dhYtq4irTY1GPXvft6k4YLjm.jpg", trailer: "", duration: 148, releaseDate: "2025-04-20", rating: 8.2, status: "NOW_SHOWING", country: "US", createdAt: "2025-01-01", updatedAt: "2025-01-01" },
  { id: "4", title: "Dune: Part Two", description: "Hành tinh cát phần 2", author: "Denis Villeneuve", image: "https://image.tmdb.org/t/p/original/1pdfLvkbY9ohJlCjQH2CZjjYVvJ.jpg", trailer: "", duration: 166, releaseDate: "2025-06-01", rating: 8.7, status: "COMING_SOON", country: "US", createdAt: "2025-01-01", updatedAt: "2025-01-01" },
  { id: "5", title: "Inside Out 2", description: "Những mảnh ghép cảm xúc 2", author: "Kelsey Mann", image: "https://image.tmdb.org/t/p/original/vpnVM9B6NMmQpWeZvVvk3S1VW1.jpg", trailer: "", duration: 100, releaseDate: "2025-06-15", rating: 7.5, status: "COMING_SOON", country: "US", createdAt: "2025-01-01", updatedAt: "2025-01-01" },
  { id: "6", title: "Deadpool & Wolverine", description: "Deadpool và Wolverine", author: "Shawn Levy", image: "https://image.tmdb.org/t/p/original/8cdWjvZQUExUUTzyp4t6EDMubfO.jpg", trailer: "", duration: 127, releaseDate: "2025-07-26", rating: 8.0, status: "COMING_SOON", country: "US", createdAt: "2025-01-01", updatedAt: "2025-01-01" },
];

export const MoviesApis = {
  getAll: async (page: number = 1) => {
    const ITEMS_PER_PAGE = 10;
    const startIndex = (page - 1) * ITEMS_PER_PAGE;
    const endIndex = startIndex + ITEMS_PER_PAGE;
    const paginated = fakeMovies.slice(startIndex, endIndex);
    return { movies: paginated, page, total: fakeMovies.length };
  },
  getNowPlaying: async () => ({ movies: fakeMovies.filter(m => m.status === "NOW_SHOWING"), total: fakeMovies.filter(m => m.status === "NOW_SHOWING").length }),
  getUpcoming: async () => ({ movies: fakeMovies.filter(m => m.status === "COMING_SOON"), total: fakeMovies.filter(m => m.status === "COMING_SOON").length }),
  getById: async (movieId: string) => fakeMovies.find(m => m.id === movieId) || fakeMovies[0],
  search: async (query: string) => {
    const filtered = fakeMovies.filter(m => m.title.toLowerCase().includes(query.toLowerCase()));
    return { movies: filtered, total: filtered.length };
  },
  getMoviesByGenre: async (genreId: number, page: number = 1) => ({ movies: fakeMovies, page, total: fakeMovies.length }),
};

export const ShowtimeApis = {
  getShowtimes: async () => [
    { id: "st1", movieId: "1", screenroomId: "sr1", startTime: "2025-05-16T09:00:00", endTime: "2025-05-16T12:00:00", movieTitle: "Avengers: Endgame", screenroomName: "Phòng 1" },
    { id: "st2", movieId: "2", screenroomId: "sr2", startTime: "2025-05-16T11:30:00", endTime: "2025-05-16T14:00:00", movieTitle: "The Batman", screenroomName: "Phòng 2" },
    { id: "st3", movieId: "3", screenroomId: "sr3", startTime: "2025-05-16T14:00:00", endTime: "2025-05-16T16:30:00", movieTitle: "Spider-Man", screenroomName: "Phòng 3" },
  ],
  createShowtime: async (data: any) => ({ id: "st" + Date.now(), ...data, movieTitle: "Avengers", screenroomName: "Phòng 1" }),
  updateShowtime: async (id: string, data: any) => ({ id, ...data }),
  deleteShowtime: async (id: string) => ({ success: true }),
};
