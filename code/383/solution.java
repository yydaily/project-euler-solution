import java.util.HashMap;
import java.util.Map;

class Solver {
    record State(long bound, int budget, int carry, boolean first) {}
    static final Map<State, Long> memo = new HashMap<>();

    static long count(long bound, int budget, int carry, boolean first) {
        if (budget < 0) return 0;
        if (bound == 0) return first ? 0 : 1;
        State key = new State(bound, budget, carry, first);
        if (memo.containsKey(key)) return memo.get(key);
        long total = 0;
        // The first digit must be nonzero after removing trailing base-five zeros.
        for (int d = first ? 1 : 0; d <= 4 && d <= bound; ++d) {
            int out = (2*d + carry) / 5;
            total += count((bound-d)/5, budget-out, out, false);
        }
        memo.put(key, total);
        return total;
    }

    static long solve(long n) {
        long total = 0;
        for (int zeros = 1; n >= 5; ++zeros) {
            n /= 5;
            total += count(n, zeros-1, 0, true);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000000L));
    }
}
