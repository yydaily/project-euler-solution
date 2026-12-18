import java.util.*;

class Solver {
    static final int LIMIT = 1000000000;
    static List<Integer> primes = new ArrayList<>();
    static Set<Integer> offsets = new HashSet<>();

    static boolean prime(int n) {
        for (int p : primes) {
            if (p > n / p)
                break;
            if (n % p == 0)
                return false;
        }
        return true;
    }

    static void visit(long value, int index) {
        int p = primes.get(index);
        while (value * p < LIMIT) {
            value *= p;
            int offset = 3;
            while (!prime((int) value + offset))
                offset += 2;
            offsets.add(offset);
            visit(value, index + 1);
        }
    }

    static int solve() {
        // The next prime after value + 1 lies below 2 * LIMIT.
        for (int n = 2; n * n <= 2 * LIMIT; ++n)
            if (prime(n))
                primes.add(n);
        visit(1, 0);
        int total = 0;
        for (int offset : offsets)
            total += offset;
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
