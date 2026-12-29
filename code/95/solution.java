import java.util.ArrayList;
import java.util.Arrays;
import java.util.Collections;
import java.util.List;

class Solver {
    public static void main(String[] args) {
        final int limit = 1_000_000;
        // Add divisors containing p, reusing smaller multiples of p already updated.
        int[] sigma = new int[limit + 1];
        Arrays.fill(sigma, 1);
        for (int p = 2; p <= limit; p++)
            if (sigma[p] == 1)
                for (int m = 1; m <= limit / p; m++)
                    sigma[p * m] += p * sigma[m];

        // Positive = divisor sum, negative = negated 1-based position, zero = finished.
        List<Integer> path = new ArrayList<>();
        int bestLength = 0, bestMember = 0;
        for (int start = 1; start <= limit; start++) {
            if (sigma[start] == 0)
                continue;
            path.clear();
            int value = start;
            while (value > 0 && value <= limit && sigma[value] > 0) {
                path.add(value);
                int successor = sigma[value] - value;
                sigma[value] = -path.size();
                value = successor;
            }

            if (value > 0 && value <= limit && sigma[value] < 0) {
                List<Integer> cycle = path.subList(-sigma[value] - 1, path.size());
                int member = Collections.min(cycle);
                if (cycle.size() > bestLength || (cycle.size() == bestLength && member < bestMember)) {
                    bestLength = cycle.size();
                    bestMember = member;
                }
            }
            for (int node : path)
                sigma[node] = 0;
        }
        System.out.println(bestMember);
    }
}
