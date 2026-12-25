package com.ptit.movie.repository.specification;

import com.ptit.movie.entity.Actor;
import com.ptit.movie.entity.Genre;
import com.ptit.movie.entity.Movie;
import com.ptit.movie.entity.MovieActor;
import com.ptit.movie.entity.enums.MovieType;
import jakarta.persistence.criteria.Join;
import jakarta.persistence.criteria.JoinType;
import jakarta.persistence.criteria.Predicate;
import org.springframework.data.jpa.domain.Specification;

import java.util.ArrayList;
import java.util.List;

public class MovieSpecification {

    public static Specification<Movie> filterMovies(String keyword, Integer genreId, MovieType type, String country, Integer year) {
        return (root, query, criteriaBuilder) -> {
            List<Predicate> predicates = new ArrayList<>();

            if (keyword != null && !keyword.trim().isEmpty()) {
                String searchKeyword = "%" + keyword.toLowerCase() + "%";
                Predicate titlePredicate = criteriaBuilder.like(criteriaBuilder.lower(root.get("title")), searchKeyword);
                
                Join<Movie, MovieActor> movieActorJoin = root.join("actors", JoinType.LEFT);
                Join<MovieActor, Actor> actorJoin = movieActorJoin.join("actor", JoinType.LEFT);
                Predicate actorPredicate = criteriaBuilder.like(criteriaBuilder.lower(actorJoin.get("fullName")), searchKeyword);

                predicates.add(criteriaBuilder.or(titlePredicate, actorPredicate));
            }

            if (genreId != null) {
                Join<Movie, Genre> genreJoin = root.join("genres", JoinType.INNER);
                predicates.add(criteriaBuilder.equal(genreJoin.get("id"), genreId));
            }

            if (type != null) {
                predicates.add(criteriaBuilder.equal(root.get("type"), type));
            }

            if (country != null && !country.trim().isEmpty()) {
                predicates.add(criteriaBuilder.equal(root.get("country"), country));
            }

            if (year != null) {
                predicates.add(criteriaBuilder.equal(
                        criteriaBuilder.function("YEAR", Integer.class, root.get("releaseDate")), year
                ));
            }

            query.distinct(true);
            return criteriaBuilder.and(predicates.toArray(new Predicate[0]));
        };
    }
}
