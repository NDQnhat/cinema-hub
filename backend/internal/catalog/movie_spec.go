package catalog

import (
	"strings"
)

type movieSearchQuery struct {
	countSQL  string
	countArgs []any
	idSQL     string
	idArgs    []any
}

// buildMovieSearchQuery builds parameterized SQL mirroring MovieSpecification.filterMovies.
// No user-supplied values are ever interpolated into the SQL strings.
func buildMovieSearchQuery(filter MovieSearchFilter, limit, offset int) movieSearchQuery {
	var joins []string
	var where []string
	var args []any

	if filter.Keyword != nil && strings.TrimSpace(*filter.Keyword) != "" {
		escaper := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
		pattern := "%" + escaper.Replace(strings.ToLower(*filter.Keyword)) + "%"
		joins = append(joins,
			"LEFT JOIN movie_actors ma ON ma.movie_id = m.id",
			"LEFT JOIN actors a ON a.id = ma.actor_id",
		)
		where = append(where, `(LOWER(m.title) LIKE ? ESCAPE '\\' OR LOWER(a.full_name) LIKE ? ESCAPE '\\')`)
		args = append(args, pattern, pattern)
	}

	if filter.GenreID != nil {
		joins = append(joins,
			"INNER JOIN movie_genres_mapping mgm ON mgm.movie_id = m.id",
		)
		where = append(where, "mgm.genre_id = ?")
		args = append(args, *filter.GenreID)
	}

	if filter.Type != nil {
		where = append(where, "m.type = ?")
		args = append(args, string(*filter.Type))
	}

	if filter.Country != nil && strings.TrimSpace(*filter.Country) != "" {
		// Java checks trim().isEmpty() but passes the raw country value into equal().
		where = append(where, "m.country = ?")
		args = append(args, *filter.Country)
	}

	if filter.Year != nil {
		where = append(where, "YEAR(m.release_date) = ?")
		args = append(args, *filter.Year)
	}

	var fromClause strings.Builder
	fromClause.WriteString("FROM movies m")
	for _, j := range joins {
		fromClause.WriteByte(' ')
		fromClause.WriteString(j)
	}
	if len(where) > 0 {
		fromClause.WriteString(" WHERE ")
		fromClause.WriteString(strings.Join(where, " AND "))
	}

	countArgs := make([]any, len(args))
	copy(countArgs, args)

	idArgs := make([]any, len(args)+2)
	copy(idArgs, args)
	idArgs[len(args)] = limit
	idArgs[len(args)+1] = offset

	return movieSearchQuery{
		countSQL:  "SELECT COUNT(DISTINCT m.id) " + fromClause.String(),
		countArgs: countArgs,
		idSQL:     "SELECT DISTINCT m.id " + fromClause.String() + " ORDER BY m.id ASC LIMIT ? OFFSET ?",
		idArgs:    idArgs,
	}
}
