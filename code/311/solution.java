import java.util.Arrays;

class Solver {
    static int[] primes;
    static int size;

    static long choose3(long n) {
        return n * (n - 1) * (n - 2) / 6;
    }

    static long extend(long budget, int start, long product, int parity) {
        long result = choose3((product + parity) / 2);
        if (product >= 3) {
            // Group all possible final primes of exponent one.
            int lo = start, hi = size;
            while (lo < hi) {
                int mid = (lo + hi) / 2;
                if (primes[mid] <= budget) lo = mid + 1;
                else hi = mid;
            }
            result += choose3(product) * (lo - start);
        }
        for (int i = start; i < size; ++i) {
            long p = primes[i];
            if (p * p > budget) break;
            // Remove the exponent-one leaf already included in the group.
            result += extend(budget / p, i + 1, 2 * product, parity) - choose3(product);
            long left = budget / (p * p);
            for (int e = 2; left > 0; ++e, left /= p) {
                result += extend(left, i + 1, (e + 1) * product, parity);
            }
        }
        return result;
    }

    static long solve(long limit) {
        long cap = limit / 4;
        int root = (int) Math.sqrt(cap);
        int bound = Math.max(root, (int) (cap / 25));
        boolean[] composite = new boolean[bound / 2 + 1];
        for (int p = 3; p * p <= bound; p += 2) {
            if (composite[p / 2]) continue;
            for (int j = p * p; j <= bound; j += 2 * p) composite[j / 2] = true;
        }
        boolean[] excluded = new boolean[root + 1];
        primes = new int[1024];
        size = 0;
        for (int p = 5; p <= bound; p += 4) {
            if (composite[p / 2]) continue;
            if (size == primes.length) primes = Arrays.copyOf(primes, 2 * size);
            primes[size++] = p;
            for (int j = p; j <= root; j += p) excluded[j] = true;
        }
        long total = 0;
        for (long t = 1; t <= root; t += 2) {
            if (excluded[(int) t]) continue;
            int parity = 0;
            for (long budget = cap / (t * t); budget >= 25; budget /= 2) {
                total += extend(budget, 0, 1, parity);
                parity ^= 1;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000L));
    }
}
