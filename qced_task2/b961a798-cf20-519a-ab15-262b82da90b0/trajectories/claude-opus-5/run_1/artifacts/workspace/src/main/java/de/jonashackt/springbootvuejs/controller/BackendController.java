package de.jonashackt.springbootvuejs.controller;

import de.jonashackt.springbootvuejs.domain.User;
import de.jonashackt.springbootvuejs.exception.UserNotFoundException;
import de.jonashackt.springbootvuejs.repository.UserRepository;
import de.jonashackt.springbootvuejs.web.PathVariables;
import de.jonashackt.springbootvuejs.web.Responses;
import io.vertx.ext.web.RoutingContext;
import jakarta.enterprise.context.ApplicationScoped;
import jakarta.inject.Inject;
import jakarta.transaction.Transactional;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

/**
 * The API endpoints below {@code /api}, routed by
 * {@link de.jonashackt.springbootvuejs.web.ApiRoutes}.
 */
@ApplicationScoped
public class BackendController {

    private static final Logger LOG = LoggerFactory.getLogger(BackendController.class);

    public static final String HELLO_TEXT = "Hello from Spring Boot Backend!";
    public static final String SECURED_TEXT = "Hello from the secured resource!";

    private final UserRepository userRepository;
    private final Responses responses;

    @Inject
    public BackendController(UserRepository userRepository, Responses responses) {
        this.userRepository = userRepository;
        this.responses = responses;
    }

    public void sayHello(RoutingContext context) {
        LOG.info("GET called on /hello resource");
        responses.text(context, HELLO_TEXT);
    }

    @Transactional
    public void addNewUser(RoutingContext context, String lastName, String firstName) {
        User savedUser = new User(firstName, lastName);
        userRepository.persist(savedUser);

        LOG.info(savedUser + " successfully saved into DB");

        responses.json(context, 201, savedUser.getId());
    }

    @Transactional
    public void getUserById(RoutingContext context, String pathVariable) {
        long id = PathVariables.asLong(pathVariable);

        User user = userRepository.findByIdOptional(id).orElseThrow(() ->
                new UserNotFoundException("The user with the id " + id + " couldn't be found in the database."));

        LOG.info("Reading user with id " + id + " from database.");

        responses.json(context, 200, user);
    }

    public void getSecured(RoutingContext context) {
        LOG.info("GET successfully called on /secured resource");
        responses.text(context, SECURED_TEXT);
    }
}
