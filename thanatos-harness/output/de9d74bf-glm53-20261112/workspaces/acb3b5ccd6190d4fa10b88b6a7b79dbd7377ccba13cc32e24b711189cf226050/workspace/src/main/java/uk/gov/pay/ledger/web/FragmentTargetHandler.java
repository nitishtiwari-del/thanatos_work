package uk.gov.pay.ledger.web;

import org.eclipse.jetty.http.HttpURI;
import org.eclipse.jetty.server.Handler;
import org.eclipse.jetty.server.Request;
import org.eclipse.jetty.server.Response;
import org.eclipse.jetty.util.Callback;

/**
 * Rejects requests whose target carries a fragment, as the servlet container the original
 * service runs on does when it parses the request target, whatever else the target carries.
 */
public class FragmentTargetHandler extends Handler.Wrapper {

    @Override
    public boolean handle(Request request, Response response, Callback callback) throws Exception {
        HttpURI uri = request.getHttpURI();
        if (uri.getFragment() != null) {
            Response.writeError(request, response, callback, 400, "Fragment");
            return true;
        }
        return getHandler().handle(request, response, callback);
    }
}
