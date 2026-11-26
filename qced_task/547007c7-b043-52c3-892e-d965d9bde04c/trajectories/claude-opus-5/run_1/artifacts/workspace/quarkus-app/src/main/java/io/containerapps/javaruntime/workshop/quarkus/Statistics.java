package io.containerapps.javaruntime.workshop.quarkus;

import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.Id;
import jakarta.persistence.Table;
import java.time.Duration;
import java.time.Instant;

/**
 * The statistics of a run, in the order its JSON representation lists them.
 */
@Entity
@Table(name = "Statistics_Quarkus")
public class Statistics {

    @GeneratedValue
    @Id
    public Long id;
    public String description;
    @Column(name = "done_at")
    public Instant doneAt = Instant.now();
    public Duration duration;
    public Framework framework = Framework.QUARKUS;
    public String parameter;
    public Type type;

    public Long getId() {
        return id;
    }

    public void setId(Long id) {
        this.id = id;
    }
}

enum Type {
    CPU, MEMORY
}

enum Framework {
    QUARKUS, MICRONAUT, SPRINGBOOT
}
