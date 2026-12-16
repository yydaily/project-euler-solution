import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.HashMap;
import java.util.HashSet;
import java.util.Map;
import java.util.Set;

class Solver {
    public static void main(String[] args) throws IOException {
        Path input = Path.of("keylog.txt");
        if (!Files.exists(input))
            input = Path.of("code/79/keylog.txt");

        Map<Character, Set<Character>> before = new HashMap<>();
        for (String triple : Files.readAllLines(input)) {
            if (triple.length() != 3)
                throw new IllegalArgumentException("Expected three digits");
            for (int i = 0; i < 3; i++) {
                char digit = triple.charAt(i);
                before.computeIfAbsent(digit, key -> new HashSet<>());
                if (i > 0)
                    before.get(digit).add(triple.charAt(i - 1));
            }
        }

        StringBuilder order = new StringBuilder();
        while (!before.isEmpty()) {
            StringBuilder ready = new StringBuilder();
            before.forEach((digit, parents) -> {
                if (parents.isEmpty())
                    ready.append(digit);
            });
            if (ready.length() != 1)
                throw new IllegalStateException("Expected a unique topological order");
            char digit = ready.charAt(0);
            order.append(digit);
            before.remove(digit);
            for (Set<Character> parents : before.values())
                parents.remove(digit);
        }
        System.out.println(order);
    }
}
