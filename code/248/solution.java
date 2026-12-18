import java.util.ArrayList;
import java.util.Collections;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

class Solver {
    static final long TARGET = 6_227_020_800L;  // 13!
    static final List<Long> primes = new ArrayList<>();
    static final List<Long> answers = new ArrayList<>();
    static final Map<Long, List<Long>> cache = new HashMap<>();

    static boolean prime(long n) {
        if (n % 2 == 0) return n == 2;
        for (long p = 3; p * p <= n; p += 2) {
            if (n % p == 0) return false;
        }
        return true;
    }

    static List<Long> candidates(long rem) {
        // The largest remaining prime factor of n must cover this factor of rem.
        int largest = 2;
        for (int q : new int[]{3, 5, 7, 11, 13}) {
            if (rem % q == 0) largest = q;
        }
        List<Long> list = new ArrayList<>();
        for (long p : primes) {
            if (p >= largest && rem % (p - 1) == 0) list.add(p);
        }
        return list;
    }

    static void search(long rem, long bound, long value) {
        if (rem == 1) {
            answers.add(value);
            if (bound > 2) answers.add(2 * value);  // phi(2) = 1
            return;
        }
        for (long p : cache.computeIfAbsent(rem, Solver::candidates)) {
            if (p >= bound) break;
            long rest = rem / (p - 1), product = value * p;
            while (true) {
                search(rest, p, product);
                if (rest % p != 0) break;
                rest /= p;
                product *= p;
            }
        }
    }

    public static void main(String[] args) {
        for (long d = 1; d * d <= TARGET; ++d) {
            if (TARGET % d != 0) continue;
            if (prime(d + 1)) primes.add(d + 1);
            if (d != TARGET / d && prime(TARGET / d + 1)) primes.add(TARGET / d + 1);
        }
        Collections.sort(primes);
        search(TARGET, TARGET + 2, 1);
        Collections.sort(answers);
        System.out.println(answers.get(149999));
    }
}
