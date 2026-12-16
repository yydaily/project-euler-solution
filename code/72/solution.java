import java.util.HashMap;
import java.util.Map;

class Solver {
    private static final Map<Integer, Long> memo = new HashMap<>();

    static long countFractions(int limit) {
        Long cached = memo.get(limit);
        if (cached != null)
            return cached;

        long total = (long) limit * (limit - 1) / 2;
        // Subtract pairs with gcd >= 2, grouping equal quotients.
        for (int first = 2; first <= limit; ) {
            int quotient = limit / first;
            int last = limit / quotient;
            total -= (last - first + 1) * countFractions(quotient);
            first = last + 1;
        }
        memo.put(limit, total);
        return total;
    }

    public static void main(String[] args) {
        System.out.println(countFractions(1_000_000));
    }
}
