package com.example.accessingdatarest;

import jakarta.enterprise.context.ApplicationScoped;
import jakarta.persistence.EntityManager;
import jakarta.transaction.Transactional;

import java.util.List;
import java.util.Optional;
import java.util.StringJoiner;

/**
 * Persistence gateway for {@link Person}, exposing the operations the REST resources need.
 */
@ApplicationScoped
public class PersonRepository {

	private final EntityManager entityManager;

	PersonRepository(EntityManager entityManager) {
		this.entityManager = entityManager;
	}

	public long count() {
		return entityManager.createQuery("select count(p) from Person p", Long.class).getSingleResult();
	}

	public Optional<Person> findById(long id) {
		return Optional.ofNullable(entityManager.find(Person.class, id));
	}

	public List<Person> findAll(List<SortOrder> orders, int offset, int limit) {
		return entityManager.createQuery("select p from Person p" + orderBy(orders), Person.class)
				.setFirstResult(offset)
				.setMaxResults(limit)
				.getResultList();
	}

	public List<Person> findByLastName(String lastName) {
		return entityManager
				.createQuery("select p from Person p where p.lastName = :name order by p.id", Person.class)
				.setParameter("name", lastName)
				.getResultList();
	}

	@Transactional
	public Person save(Person person) {
		Person saved = entityManager.merge(person);
		entityManager.flush();
		return saved;
	}

	@Transactional
	public void delete(Person person) {
		entityManager.remove(entityManager.contains(person) ? person : entityManager.merge(person));
		entityManager.flush();
	}

	@Transactional
	public void deleteAll() {
		entityManager.createQuery("delete from Person").executeUpdate();
	}

	private static String orderBy(List<SortOrder> orders) {
		StringJoiner joiner = new StringJoiner(", ", " order by ", "");
		for (SortOrder order : orders) {
			joiner.add("p." + order.property() + (order.ascending() ? " asc" : " desc"));
		}
		joiner.add("p.id asc");
		return joiner.toString();
	}
}
