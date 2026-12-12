import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;

import java.io.IOException;
import java.io.OutputStream;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;

public class SimpleServer {

    public static void main(String[] args) throws IOException {
        int port = 8080;
        HttpServer server = HttpServer.create(new InetSocketAddress(port), 0);

        // GET /
        server.createContext("/", exchange -> {
            if (!exchange.getRequestMethod().equalsIgnoreCase("GET")) {
                send(exchange, 405, "{\"error\":\"Method not allowed\"}");
                return;
            }
            send(exchange, 200, "{\"status\":\"ok\",\"message\":\"Java server is running\"}");
        });

        // GET /hello?name=Asha
        server.createContext("/hello", exchange -> {
            String query = exchange.getRequestURI().getQuery();
            String name = "World";
            if (query != null && query.startsWith("name=")) {
                name = query.substring(5);
            }
            send(exchange, 200, "{\"message\":\"Hello, " + name + "!\"}");
        });

        // POST /echo  (returns the request body)
        server.createContext("/echo", exchange -> {
            if (!exchange.getRequestMethod().equalsIgnoreCase("POST")) {
                send(exchange, 405, "{\"error\":\"Use POST\"}");
                return;
            }
            String body = new String(exchange.getRequestBody().readAllBytes(), StandardCharsets.UTF_8);
            send(exchange, 200, body);
        });

        server.setExecutor(null); // default executor
        server.start();
        System.out.println("Server running on http://localhost:" + port);
    }

    private static void send(HttpExchange exchange, int status, String body) throws IOException {
        byte[] bytes = body.getBytes(StandardCharsets.UTF_8);
        exchange.getResponseHeaders().set("Content-Type", "application/json");
        exchange.sendResponseHeaders(status, bytes.length);
        try (OutputStream os = exchange.getResponseBody()) {
            os.write(bytes);
        }
    }
}
