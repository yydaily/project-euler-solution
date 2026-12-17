import java.util.Arrays;

class Solver {
    private static final int FULL = (1 << 9) - 1;
    // All nine digits sum to 45, so every possible prime has at most eight digits.
    private static final int[] PRIMES = primesUpTo(10000);

    private static int[] primesUpTo(int limit) {
        boolean[] composite = new boolean[limit + 1];
        int[] primes = new int[limit];
        int count = 0;
        for (int p = 2; p <= limit; p++) {
            if (composite[p])
                continue;
            primes[count++] = p;
            for (int i = p * p; i <= limit; i += p)
                composite[i] = true;
        }
        return Arrays.copyOf(primes, count);
    }

    private static boolean isPrime(int n) {
        if (n < 10)
            return n == 2 || n == 3 || n == 5 || n == 7;
        if (n % 2 == 0 || n % 5 == 0 || n % 3 == 0)
            return false;
        for (int p : PRIMES) {
            if (p * p > n)
                break;
            if (n % p == 0)
                return false;
        }
        return true;
    }

    private static void visit(int value, int used, int[] counts) {
        if (isPrime(value))
            counts[used]++;
        if (value >= 10_000_000)
            return;
        for (int digit = 1; digit <= 9; digit++) {
            int bit = 1 << (digit - 1);
            if ((used & bit) == 0)
                visit(value * 10 + digit, used | bit, counts);
        }
    }

    public static void main(String[] args) {
        int[] counts = new int[FULL + 1], ways = new int[FULL + 1];
        visit(0, 0, counts);
        ways[0] = 1;
        for (int mask = 1; mask <= FULL; mask++) {
            // Only one prime in the set contains the smallest remaining digit.
            int first = mask & -mask;
            for (int part = mask; part != 0; part = (part - 1) & mask)
                if ((part & first) != 0)
                    ways[mask] += counts[part] * ways[mask ^ part];
        }
        System.out.println(ways[FULL]);
    }
}
