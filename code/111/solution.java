import java.util.ArrayList;
import java.util.List;

class Solver {
    private static final List<Integer> primes = primesUpTo(100000);

    private static List<Integer> primesUpTo(int limit) {
        boolean[] composite = new boolean[limit + 1];
        List<Integer> result = new ArrayList<>();
        for (int p = 2; p <= limit; p++) {
            if (composite[p])
                continue;
            result.add(p);
            if (p <= limit / p)
                for (int i = p * p; i <= limit; i += p)
                    composite[i] = true;
        }
        return result;
    }

    private static boolean isPrime(long n) {
        for (int p : primes) {
            if ((long) p * p > n)
                break;
            if (n % p == 0)
                return false;
        }
        return n >= 2;
    }

    // Fill the remaining places with exactly 'changes' digits different from d.
    private static long search(int d, int left, int changes, long prefix) {
        if (left == 0)
            return isPrime(prefix) ? prefix : 0;

        int reserved = left > 1 && (d % 2 == 0 || d == 5) ? 1 : 0;
        long sum = 0;
        for (int digit = prefix == 0 ? 1 : 0; digit <= 9; digit++) {
            if (left == 1 && (digit % 2 == 0 || digit == 5))
                continue;
            int remaining = changes - (digit == d ? 0 : 1);
            if (remaining >= reserved && remaining < left)
                sum += search(d, left - 1, remaining, 10 * prefix + digit);
        }
        return sum;
    }

    public static void main(String[] args) {
        final int length = 10;
        long total = 0;
        for (int d = 0; d <= 9; d++) {
            for (int changes = 0; changes <= length; changes++) {
                long sum = search(d, length, changes, 0);
                if (sum > 0) {
                    total += sum;
                    break;
                }
            }
        }
        System.out.println(total);
    }
}
