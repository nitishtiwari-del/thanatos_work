package uk.gov.pay.ledger.util.serialiser;

import com.fasterxml.jackson.annotation.JsonCreator;
import com.fasterxml.jackson.databind.BeanDescription;
import com.fasterxml.jackson.databind.DeserializationConfig;
import com.fasterxml.jackson.databind.DeserializationContext;
import com.fasterxml.jackson.databind.JsonDeserializer;
import com.fasterxml.jackson.databind.deser.Deserializers;
import com.fasterxml.jackson.databind.deser.std.StdScalarDeserializer;
import com.fasterxml.jackson.databind.module.SimpleModule;
import com.fasterxml.jackson.core.JsonParser;

import java.io.IOException;
import java.lang.annotation.Annotation;
import java.lang.reflect.Field;
import java.util.Arrays;
import java.util.List;

/**
 * Reads the enums of the events the service is sent the way it always has: ignoring case, spaces and the
 * difference between dashes, dots and underscores. Enums that say how they are to be read, with a creator
 * or with annotations on their constants, are left to Jackson.
 */
public class LenientEnumModule extends SimpleModule {

    @Override
    public void setupModule(SetupContext context) {
        super.setupModule(context);
        context.addDeserializers(new LenientEnumDeserializers());
    }

    private static class LenientEnumDeserializers extends Deserializers.Base {

        @Override
        public JsonDeserializer<?> findEnumDeserializer(Class<?> type, DeserializationConfig config,
                                                        BeanDescription description) {
            if (hasCreator(description) || hasAnnotatedConstants(type)) {
                return null;
            }
            return new LenientEnumDeserializer<>(type);
        }

        private boolean hasCreator(BeanDescription description) {
            return description.getFactoryMethods().stream()
                    .anyMatch(method -> method.hasAnnotation(JsonCreator.class));
        }

        private boolean hasAnnotatedConstants(Class<?> type) {
            return Arrays.stream(type.getFields())
                    .map(Field::getAnnotations)
                    .flatMap(Arrays::stream)
                    .map(Annotation::annotationType)
                    .anyMatch(annotation -> annotation.getPackage().getName()
                            .equals(JsonCreator.class.getPackage().getName()));
        }
    }

    private static class LenientEnumDeserializer<T extends Enum<T>> extends StdScalarDeserializer<T> {

        private final List<T> constants;

        @SuppressWarnings("unchecked")
        LenientEnumDeserializer(Class<?> type) {
            super(type);
            this.constants = List.of((T[]) type.getEnumConstants());
        }

        @Override
        public T deserialize(JsonParser parser, DeserializationContext context) throws IOException {
            String text = parser.getText()
                    .replace(" ", "")
                    .replace("\n", "")
                    .replace("\r", "")
                    .replace("\t", "")
                    .replace('-', '_')
                    .replace('.', '_');

            for (T constant : constants) {
                if (constant.name().equalsIgnoreCase(text) || constant.toString().equalsIgnoreCase(text)) {
                    return constant;
                }
            }
            throw context.weirdStringException(parser.getText(), handledType(),
                    "value not one of declared Enum instance names: " + constants);
        }
    }
}
