package io.containerapps.javaruntime.workshop.springboot;

import io.micronaut.data.annotation.Repository;
import io.micronaut.data.repository.GenericRepository;

import java.util.List;

@Repository
interface StatisticsRepository extends GenericRepository<Statistics, Long> {

    Statistics save(Statistics statistics);

    List<Statistics> findAll();
}
