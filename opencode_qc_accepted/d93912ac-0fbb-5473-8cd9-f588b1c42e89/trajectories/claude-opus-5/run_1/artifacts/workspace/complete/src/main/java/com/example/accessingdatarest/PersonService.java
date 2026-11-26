package com.example.accessingdatarest;

import java.util.List;
import java.util.function.Consumer;

import jakarta.enterprise.context.ApplicationScoped;
import jakarta.inject.Inject;
import jakarta.transaction.Transactional;

import io.quarkus.hibernate.orm.panache.PanacheQuery;
import io.quarkus.panache.common.Page;

/**
 * The repository seen by the endpoints: every write runs in a transaction of its own, so that the
 * entity it returns is already stored by the time the answer is written.
 */
@ApplicationScoped
public class PersonService {

	@Inject
	PersonRepository repository;

	/** A slice of the collection together with the total number of entries. */
	public record Slice(List<Person> content, long total) {
	}

	public Slice page(int number, int size, String orderBy) {
		PanacheQuery<Person> query = orderBy == null ? repository.findAll() : repository.find(orderBy);
		long total = query.count();
		return new Slice(query.page(Page.of(number, size)).list(), total);
	}

	public Person find(long id) {
		return repository.findById(id);
	}

	public List<Person> findByLastName(String name) {
		return repository.findByLastName(name);
	}

	@Transactional
	public Person create(Person person) {
		repository.persist(person);
		repository.flush();
		return person;
	}

	/** Applies a change to a stored person, or returns {@code null} if there is no such person. */
	@Transactional
	public Person write(long id, Consumer<Person> change) {
		Person person = repository.findById(id);
		if (person != null) {
			change.accept(person);
		}
		return person;
	}

	/** Deletes a stored person and returns it, or returns {@code null} if there is no such person. */
	@Transactional
	public Person delete(long id) {
		Person person = repository.findById(id);
		if (person != null) {
			repository.delete(person);
		}
		return person;
	}
}
