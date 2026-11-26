package io.containerapps.javaruntime.workshop.quarkus;

import io.micronaut.data.annotation.Repository;
import io.micronaut.data.repository.CrudRepository;

import java.util.List;

@Repository
public interface StatisticsRepository extends CrudRepository<Statistics, Long> {

    @Override
    List<Statistics> findAll();
}
