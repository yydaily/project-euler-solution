import java.util.HashMap;
import java.util.Map;

class Solver {
    private static final Map<Integer, Long> memo = new HashMap<>();

    // Sum floor(i / divisor) for i from 0 through n.
    private static long floorSum(int n, int divisor) {
        long q = n / divisor;
        return divisor * q * (q - 1) / 2 + q * (n % divisor + 1);
    }

    static long countFractions(int limit) {
        Long cached = memo.get(limit);
        if (cached != null)
            return cached;

        long total = floorSum(limit - 1, 2) - floorSum(limit, 3);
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
        System.out.println(countFractions(12_000));
    }
}
