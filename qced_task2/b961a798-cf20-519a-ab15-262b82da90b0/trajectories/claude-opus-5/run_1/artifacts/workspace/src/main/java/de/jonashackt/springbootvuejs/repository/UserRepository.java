package de.jonashackt.springbootvuejs.repository;


import de.jonashackt.springbootvuejs.domain.User;
import io.quarkus.hibernate.orm.panache.PanacheRepositoryBase;
import jakarta.enterprise.context.ApplicationScoped;

import java.util.List;

@ApplicationScoped
public class UserRepository implements PanacheRepositoryBase<User, Long> {

    public List<User> findByLastName(String lastname) {
        return list("lastName", lastname);
    }

    public List<User> findByFirstName(String firstname) {
        return list("firstName", firstname);
    }

}
