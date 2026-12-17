import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

class Solver {
    // Each entry stores the first position of a character in source.
    static List<Integer> positions(String source, String target) {
        List<Integer> order = new ArrayList<>();
        for (char ch : target.toCharArray())
            order.add(source.indexOf(ch));
        return order;
    }

    public static void main(String[] args) throws IOException {
        Path input = Path.of("in");
        if (!Files.exists(input))
            input = Path.of("code/98/in");
        String[] words = Files.readString(input).trim().replace("\"", "").split(",");
        Map<String, List<String>> groups = new HashMap<>();
        Map<List<Integer>, List<List<Integer>>> orders = new HashMap<>();
        int longest = 0;
        for (String word : words) {
            char[] letters = word.toCharArray();
            Arrays.sort(letters);
            List<String> group = groups.computeIfAbsent(new String(letters), k -> new ArrayList<>());
            for (String first : group) {
                if (!first.equals(word)) {
                    orders.computeIfAbsent(positions(first, first), k -> new ArrayList<>())
                          .add(positions(first, word));
                    longest = Math.max(longest, word.length());
                }
            }
            group.add(word);
        }

        long limit = 1, best = 0;
        for (int i = 0; i < longest; i++)
            limit *= 10;
        for (long root = 1; root * root < limit; root++) {
            long square = root * root;
            String digits = Long.toString(square);
            for (List<Integer> order : orders.getOrDefault(positions(digits, digits), List.of())) {
                if (digits.charAt(order.get(0)) == '0')
                    continue;
                long other = 0;
                for (int i : order)
                    other = 10 * other + (digits.charAt(i) - '0');
                long r = (long) Math.sqrt(other);
                if (r * r == other)
                    best = Math.max(best, Math.max(square, other));
            }
        }
        System.out.println(best);
    }
}
