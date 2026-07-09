package com.ptit.movie.controller;

import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.web.servlet.mvc.method.RequestMappingInfo;
import org.springframework.web.servlet.mvc.method.annotation.RequestMappingHandlerMapping;

import java.util.Set;
import java.util.TreeSet;
import java.util.stream.Collectors;

import static org.assertj.core.api.Assertions.assertThat;

@SpringBootTest
class ApiRouteMappingTest {

    @Autowired
    private RequestMappingHandlerMapping requestMappingHandlerMapping;

    @Test
    void registersCoreApiRoutes() {
        Set<String> registeredRoutes = requestMappingHandlerMapping.getHandlerMethods()
                .keySet()
                .stream()
                .flatMap(info -> routePatterns(info).stream())
                .collect(Collectors.toCollection(TreeSet::new));

        assertThat(registeredRoutes)
                .contains(
                        "/auth/login",
                        "/auth/me",
                        "/auth/register",
                        "/auth/change-password",
                        "/movies",
                        "/movies/{id}",
                        "/showtimes/{id}",
                        "/showtimes/by-movie",
                        "/seats/showtime/{showtimeId}",
                        "/bookings",
                        "/payments/initiate",
                        "/payments/sepay/create",
                        "/payments/payos/create",
                        "/admin/movies",
                        "/staff/bookings"
                );
    }

    private Set<String> routePatterns(RequestMappingInfo info) {
        if (info.getPathPatternsCondition() != null) {
            return info.getPathPatternsCondition()
                    .getPatternValues();
        }
        if (info.getPatternsCondition() != null) {
            return info.getPatternsCondition()
                    .getPatterns();
        }
        return Set.of();
    }
}
