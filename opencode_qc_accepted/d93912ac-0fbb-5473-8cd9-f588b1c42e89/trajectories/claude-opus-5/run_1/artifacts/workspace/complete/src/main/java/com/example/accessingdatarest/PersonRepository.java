package com.example.accessingdatarest;

import java.util.List;

import jakarta.enterprise.context.ApplicationScoped;

import io.quarkus.hibernate.orm.panache.PanacheRepository;

@ApplicationScoped
public class PersonRepository implements PanacheRepository<Person> {

	public List<Person> findByLastName(String name) {
		return list("lastName", name);
	}
}
