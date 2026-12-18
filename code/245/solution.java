import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;

class Solver {
    static final long LIMIT = 200_000_000_000L;
    static final int[] PRIMES = sieve((int) Math.sqrt(LIMIT));

    static int[] sieve(int bound) {
        boolean[] composite = new boolean[bound + 1];
        int[] primes = new int[bound / 2];
        int count = 0;
        for (int p = 3; p <= bound; p += 2) {
            if (composite[p]) continue;
            primes[count++] = p;
            for (long i = (long) p * p; i <= bound; i += 2 * p) composite[(int) i] = true;
        }
        return Arrays.copyOf(primes, count);
    }

    static long gcd(long a, long b) {
        while (b != 0) {
            long next = a % b;
            a = b;
            b = next;
        }
        return a;
    }

    // Candidates are odd, greater than 2, and at most LIMIT.
    static boolean isPrime(long q) {
        for (long p : PRIMES) {
            if (p * p > q) break;
            if (q % p == 0) return false;
        }
        return true;
    }

    static long semiprimes() {
        long total = 0;
        for (long p : PRIMES) {
            // For n = p*q, p + q - 1 divides p^2 - p + 1.
            long value = p * p - p + 1, rest = value;
            List<Long> divisors = new ArrayList<>();
            divisors.add(1L);
            for (long r : PRIMES) {
                if (r * r > rest) break;
                if (rest % r != 0) continue;
                int count = divisors.size();
                long power = 1;
                do {
                    rest /= r;
                    power *= r;
                    for (int i = 0; i < count; ++i) divisors.add(divisors.get(i) * power);
                } while (rest % r == 0);
            }
            if (rest > 1) {
                int count = divisors.size();
                for (int i = 0; i < count; ++i) divisors.add(divisors.get(i) * rest);
            }
            for (long d : divisors) {
                long q = value / d - p + 1;
                if (q > p && q <= LIMIT / p && isPrime(q)) total += p * q;
            }
        }
        return total;
    }

    static long extend(long m, long phi, int start) {
        long total = 0;
        for (int j = start; j < PRIMES.length; ++j) {
            long p = PRIMES[j], a = m * p, high = LIMIT / a;
            if (high <= p) break;
            if (gcd(m, p - 1) != 1) continue;
            long b = phi * (p - 1), diff = a - b;
            // k = (a*q - 1)/(diff*q + b) increases with the last prime q.
            long lowK = (a * p - 1) / (diff * p + b);
            long highK = (a * high - 1) / (diff * high + b);
            for (long k = 2 * (lowK / 2 + 1); k <= highK; k += 2) {
                long den = a - k * diff, num = k * b + 1;
                if (num % den == 0 && isPrime(num / den)) total += a * (num / den);
            }
            if (p * p < high) total += extend(a, b, j + 1);
        }
        return total;
    }

    public static void main(String[] args) {
        long total = semiprimes();
        for (int i = 0; i < PRIMES.length; ++i) {
            long p = PRIMES[i];
            if (p * p * p > LIMIT) break;
            total += extend(p, p - 1, i + 1);
        }
        System.out.println(total);
    }
}
