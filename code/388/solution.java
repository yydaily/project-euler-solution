import java.math.BigInteger;
import java.util.HashMap;
import java.util.Map;

class Solver {
    static final int LIMIT = 2000000;
    static final int[] prefix = new int[LIMIT+1];
    static final Map<Long, Long> memo = new HashMap<>();

    static void sieve() {
        boolean[] composite = new boolean[LIMIT+1];
        for (int i = 1; i <= LIMIT; ++i) prefix[i] = 1;
        for (int p = 2; p <= LIMIT; ++p) {
            if (composite[p]) continue;
            for (int i = p; i <= LIMIT; i += p) {
                prefix[i] = -prefix[i];
                composite[i] = true;
            }
            for (long i = (long) p*p; i <= LIMIT; i += (long) p*p) prefix[(int) i] = 0;
        }
        for (int i = 1; i <= LIMIT; ++i) prefix[i] += prefix[i-1];
    }

    static long mertens(long x) {
        if (x <= LIMIT) return prefix[(int) x];
        if (memo.containsKey(x)) return memo.get(x);
        long result = 1;
        for (long left = 2, right; left <= x; left = right+1) {
            long q = x / left;
            right = x / q;
            result -= (right-left+1) * mertens(q);
        }
        memo.put(x, result);
        return result;
    }

    public static void main(String[] args) {
        sieve();
        long n = 10000000000L, previous = 0;
        BigInteger total = BigInteger.ZERO;
        // Sum mu(d) times the number of nonzero points divisible by d.
        for (long left = 1, right; left <= n; left = right+1) {
            long q = n / left;
            right = n / q;
            long current = mertens(right);
            BigInteger points = BigInteger.valueOf(q+1).pow(3).subtract(BigInteger.ONE);
            total = total.add(points.multiply(BigInteger.valueOf(current-previous)));
            previous = current;
        }
        String digits = total.toString();
        System.out.println(digits.substring(0, 9) + digits.substring(digits.length()-9));
    }
}
