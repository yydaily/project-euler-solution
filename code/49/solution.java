import java.util.Arrays;
import java.util.HashMap;
import java.util.HashSet;
import java.util.Map;
import java.util.Set;

class Solver {
    public static void main(String[] args) {
        final int limit = 10_000;
        boolean[] composite = new boolean[limit];
        for (int p = 2; p * p < limit; p++) {
            if (!composite[p]) {
                for (int m = p * p; m < limit; m += p) {
                    composite[m] = true;
                }
            }
        }

        Map<String, Set<Integer>> groups = new HashMap<>();
        for (int c = 1001; c < limit; c += 2) {
            if (composite[c]) {
                continue;
            }

            char[] digits = Integer.toString(c).toCharArray();
            Arrays.sort(digits);
            Set<Integer> group = groups.computeIfAbsent(new String(digits), key -> new HashSet<>());

            // Both endpoints are odd. The midpoint must be an earlier prime in this group.
            for (int a : group) {
                int b = (a + c) / 2;
                if (group.contains(b) && !(a == 1487 && c == 8147)) {
                    System.out.println("" + a + b + c);
                    return;
                }
            }
            group.add(c);
        }
    }
}
