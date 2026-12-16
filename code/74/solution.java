import java.util.HashMap;
import java.util.HashSet;
import java.util.Map;
import java.util.Set;

class Solver {
    private static final int[] FACTORIAL = {1, 1, 2, 6, 24, 120, 720, 5040, 40320, 362880};

    static int chainLength(int value) {
        Set<Integer> seen = new HashSet<>();
        while (seen.add(value)) {
            int sum = 0;
            for (; value > 0; value /= 10)
                sum += FACTORIAL[value % 10];
            value = sum;
        }
        return seen.size();
    }

    public static void main(String[] args) {
        // Group six-digit strings by their first factorial sum. Ignore leading zeros.
        Map<Integer, Integer> ways = new HashMap<>();
        ways.put(0, 1);
        for (int pos = 0; pos < 6; pos++) {
            Map<Integer, Integer> next = new HashMap<>();
            for (Map.Entry<Integer, Integer> entry : ways.entrySet()) {
                int sum = entry.getKey();
                for (int digit = 0; digit <= 9; digit++) {
                    int added = (sum == 0 && digit == 0) ? 0 : FACTORIAL[digit];
                    next.merge(sum + added, entry.getValue(), Integer::sum);
                }
            }
            ways = next;
        }

        // The only cycles have length at most 3, so a 60-term chain starts off-cycle.
        int answer = 0;
        for (Map.Entry<Integer, Integer> entry : ways.entrySet()) {
            int sum = entry.getKey();
            if (sum != 0 && chainLength(sum) == 59)
                answer += entry.getValue();
        }
        System.out.println(answer);
    }
}
