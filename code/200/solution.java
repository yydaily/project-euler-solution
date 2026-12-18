import java.util.ArrayList;
import java.util.Collections;
import java.util.List;
import java.util.stream.IntStream;

class Solver {
    static final long LIMIT = 1_000_000_000_000L;

    static int[] sieve(int maximum) {
        boolean[] composite = new boolean[maximum + 1];
        for (int p = 2; p * p <= maximum; ++p) {
            if (composite[p]) continue;
            for (int k = p * p; k <= maximum; k += p) composite[k] = true;
        }
        return IntStream.rangeClosed(2, maximum).filter(p -> !composite[p]).toArray();
    }

    static boolean isPrime(long n, int[] primes) {
        for (long p : primes) {
            if (p * p > n) break;
            if (n % p == 0) return false;
        }
        return n > 1;
    }

    static boolean primeProof(long n, int[] primes) {
        for (long place = 1; place <= n; place *= 10) {
            long digit = n / place % 10;
            for (int replacement = 0; replacement < 10; ++replacement) {
                if (replacement == digit) continue;
                if (isPrime(n + (replacement - digit) * place, primes)) return false;
            }
            // Other positions cannot remove the factor 2 or 5.
            if (n % 2 == 0 || n % 5 == 0) break;
        }
        return true;
    }

    public static void main(String[] args) {
        // A digit change still leaves the number below 10^12.
        int[] primes = sieve(1_000_000);
        List<Long> candidates = new ArrayList<>();
        for (long q : primes) {
            long cube = q * q * q;
            if (4 * cube >= LIMIT) break;
            long maxSquare = (LIMIT - 1) / cube;
            for (long p : primes) {
                if (p * p > maxSquare) break;
                if (p == q) continue;
                long n = p * p * cube;
                if (Long.toString(n).contains("200")) candidates.add(n);
            }
        }
        Collections.sort(candidates);
        int count = 0;
        for (long n : candidates) {
            if (primeProof(n, primes) && ++count == 200) {
                System.out.println(n);
                return;
            }
        }
        throw new IllegalStateException("Search bound too small");
    }
}
