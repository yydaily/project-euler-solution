import java.util.HashMap;
import java.util.Map;

class Solver {
    private static final int[] FACTORIAL = {1, 1, 2, 6, 24, 120, 720, 5040, 40320, 362880};

    // Seed every member of the three nontrivial cycles given in the problem.
    private static final Map<Integer, Integer> lengths = new HashMap<>(Map.of(
        169, 3, 363601, 3, 1454, 3,
        871, 2, 45361, 2, 872, 2, 45362, 2
    ));

    static int chainLength(int value) {
        Integer cached = lengths.get(value);
        if (cached != null)
            return cached;

        int sum = 0;
        for (int n = value; n > 0; n /= 10)
            sum += FACTORIAL[n % 10];
        int length = sum == value ? 1 : 1 + chainLength(sum);
        lengths.put(value, length);
        return length;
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
