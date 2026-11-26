package de.jonashackt.springbootvuejs.repository;

import de.jonashackt.springbootvuejs.domain.User;
import io.quarkus.test.TestTransaction;
import io.quarkus.test.junit.QuarkusTest;
import jakarta.inject.Inject;
import org.junit.jupiter.api.Test;

import java.util.List;

import static org.hamcrest.MatcherAssert.assertThat;
import static org.hamcrest.Matchers.contains;

@QuarkusTest
public class UserRepositoryTest {

    @Inject
    private UserRepository users;

    private final User norbertSiegmund = new User("Norbert", "Siegmund");
    private final User jonasHecht = new User("Jonas", "Hecht");

    // The users are added inside the transaction of the test method, which is rolled back
    // afterwards - so every test starts with the two users and nothing else.
    public void fillSomeDataIntoOurDb() {
        users.deleteAll();

        // Add new Users to Database
        users.persist(norbertSiegmund, jonasHecht);
    }

    @Test
    @TestTransaction
    public void testFindByLastName() throws Exception {
        fillSomeDataIntoOurDb();

        // Search for specific User in Database according to lastname
        List<User> usersWithLastNameSiegmund = users.findByLastName("Siegmund");

        assertThat(usersWithLastNameSiegmund, contains(norbertSiegmund));
    }


    @Test
    @TestTransaction
    public void testFindByFirstName() throws Exception {
        fillSomeDataIntoOurDb();

        // Search for specific User in Database according to firstname
        List<User> usersWithFirstNameJonas = users.findByFirstName("Jonas");

        assertThat(usersWithFirstNameJonas, contains(jonasHecht));
    }

}
