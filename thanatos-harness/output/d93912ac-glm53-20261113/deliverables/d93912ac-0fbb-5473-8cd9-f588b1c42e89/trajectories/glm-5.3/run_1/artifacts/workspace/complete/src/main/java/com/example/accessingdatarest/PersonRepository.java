package com.example.accessingdatarest;

import java.util.ArrayList;
import java.util.List;
import java.util.function.Function;

import io.quarkus.arc.Arc;
import io.quarkus.hibernate.orm.panache.Panache;
import io.quarkus.narayana.jta.QuarkusTransaction;
import jakarta.enterprise.context.ApplicationScoped;
import jakarta.persistence.EntityManager;
import jakarta.persistence.criteria.CriteriaBuilder;
import jakarta.persistence.criteria.CriteriaQuery;
import jakarta.persistence.criteria.Order;
import jakarta.persistence.criteria.Root;

/**
 * Access to the persisted people, with the paging, sorting and semantics of the original
 * service's repository.
 */
@ApplicationScoped
public class PersonRepository {

    /**
     * A page of people. "totalElements" counts every person, exactly like the original
     * service reports.
     */
    record PageOf(List<Person> items, long totalElements) {
    }

    /**
     * A single unit of work; the original service runs every request inside one.
     */
    <T> T inTransaction(Function<EntityManager, T> work) {
        return QuarkusTransaction.requiringNew().call(() -> work.apply(entityManager()));
    }

    private EntityManager entityManager() {
        return Arc.container().instance(EntityManager.class).get();
    }

    long count() {
        return inTransaction(em -> em.createQuery("select count(p) from Person p", Long.class).getSingleResult());
    }

    PageOf page(int number, int size, List<Ordering> orders) {
        return inTransaction(em -> {
            CriteriaBuilder cb = em.getCriteriaBuilder();
            CriteriaQuery<Person> query = cb.createQuery(Person.class);
            Root<Person> root = query.from(Person.class);
            List<Order> jpaOrders = new ArrayList<>();
            for (Ordering ordering : orders) {
                if (root.get(ordering.property()) == null) {
                    continue;
                }
                if ("desc".equals(ordering.direction())) {
                    jpaOrders.add(cb.desc(root.get(ordering.property())));
                } else {
                    jpaOrders.add(cb.asc(root.get(ordering.property())));
                }
            }
            if (jpaOrders.isEmpty()) {
                jpaOrders.add(cb.asc(root.get("id")));
            }
            query.orderBy(jpaOrders);
            List<Person> items = em.createQuery(query)
                    .setFirstResult(number * size)
                    .setMaxResults(size)
                    .getResultList();
            Long total = em.createQuery("select count(p) from Person p", Long.class).getSingleResult();
            return new PageOf(items, total);
        });
    }

    List<Person> byLastName(String lastName) {
        return inTransaction(em -> {
            if (lastName == null) {
                return em.createQuery("select p from Person p where p.lastName is null", Person.class)
                        .getResultList();
            }
            return em.createQuery("select p from Person p where p.lastName = :name", Person.class)
                    .setParameter("name", lastName)
                    .getResultList();
        });
    }

    Person byId(long id) {
        return inTransaction(em -> em.find(Person.class, id));
    }

    /** Merges the person the way the original service's save does. */
    Person save(Person person) {
        return inTransaction(em -> em.merge(person));
    }

    Person create(String firstName, String lastName) {
        return inTransaction(em -> {
            Person person = new Person(firstName, lastName);
            em.persist(person);
            return person;
        });
    }

    void remove(long id) {
        inTransaction(em -> {
            Person found = em.find(Person.class, id);
            if (found != null) {
                em.remove(found);
            }
            return null;
        });
    }

    /** A requested sort ordering, already validated against the entity's properties. */
    record Ordering(String property, String direction) {
    }
}
