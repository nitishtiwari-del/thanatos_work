package uk.gov.pay.ledger.app.web;

import org.springframework.http.InvalidMediaTypeException;
import org.springframework.http.MediaType;
import org.springframework.stereotype.Component;
import org.springframework.web.HttpMediaTypeNotAcceptableException;

import java.util.List;
import java.util.Map;
import java.util.stream.Collectors;

/**
 * Chooses the media type of an answer the way the service always has: the media types an endpoint can
 * produce carry a server side quality factor, and the one with the highest product of the quality factor
 * and the quality value the request asks for wins. The parameters the request asked for, such as a
 * charset, are kept.
 */
@Component
public class MediaTypeSelector {

    private static final String QUALITY_PARAMETER = "q";

    public record Producible(MediaType mediaType, double qualityFactor) {

        public static Producible of(String mediaType, double qualityFactor) {
            return new Producible(MediaType.parseMediaType(mediaType), qualityFactor);
        }
    }

    public MediaType select(String acceptHeader, List<Producible> producible)
            throws HttpMediaTypeNotAcceptableException {
        List<MediaType> accepted = parse(acceptHeader);

        MediaType selected = null;
        double bestQuality = 0;
        for (MediaType acceptedType : accepted) {
            for (Producible candidate : producible) {
                if (!acceptedType.isCompatibleWith(candidate.mediaType())) {
                    continue;
                }
                double quality = acceptedType.getQualityValue() * candidate.qualityFactor();
                if (quality > bestQuality) {
                    bestQuality = quality;
                    selected = withParametersOf(candidate.mediaType(), acceptedType);
                }
            }
        }

        if (selected == null) {
            throw new HttpMediaTypeNotAcceptableException(producible.stream()
                    .map(Producible::mediaType)
                    .collect(Collectors.toList()));
        }
        return selected;
    }

    private List<MediaType> parse(String acceptHeader) throws HttpMediaTypeNotAcceptableException {
        if (acceptHeader == null || acceptHeader.isBlank()) {
            return List.of(MediaType.ALL);
        }
        try {
            return MediaType.parseMediaTypes(acceptHeader);
        } catch (InvalidMediaTypeException e) {
            throw new HttpMediaTypeNotAcceptableException(e.getMessage());
        }
    }

    private MediaType withParametersOf(MediaType mediaType, MediaType acceptedType) {
        Map<String, String> parameters = acceptedType.getParameters().entrySet().stream()
                .filter(parameter -> !QUALITY_PARAMETER.equals(parameter.getKey()))
                .collect(Collectors.toMap(Map.Entry::getKey, Map.Entry::getValue));
        return parameters.isEmpty() ? mediaType : new MediaType(mediaType, parameters);
    }
}
