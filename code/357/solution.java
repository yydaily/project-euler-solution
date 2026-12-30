import java.util.*;

class Solver {
    static boolean valid(int n, boolean[] composite, List<Integer> small) {
        int rest = n / 2;
        List<Integer> divisors = new ArrayList<>();
        divisors.add(1);
        for (int p : small) {
            if (p * p > rest) break;
            if (rest % p != 0) continue;
            rest /= p;
            if (rest % p == 0 || composite[(p + n / p) / 2]) return false;
            int size = divisors.size();
            for (int i = 0; i < size; ++i) divisors.add(divisors.get(i) * p);
            // The odd sieve can recognize the last prime factor immediately.
            if (!composite[rest / 2]) break;
        }
        if (rest > 1) {
            int size = divisors.size();
            for (int i = 0; i < size; ++i) divisors.add(divisors.get(i) * rest);
        }
        // Every divisor pair has exactly one odd member.
        for (int d : divisors) {
            if (composite[(d + n / d) / 2]) return false;
        }
        return true;
    }

    static long solve(int limit) {
        // Index i represents the odd number 2*i+1.
        boolean[] composite = new boolean[limit / 2 + 1];
        List<Integer> small = new ArrayList<>();
        for (int p = 3; p * p <= limit + 1; p += 2) {
            if (composite[p / 2]) continue;
            small.add(p);
            for (int j = p * p / 2; j <= limit / 2; j += p) composite[j] = true;
        }
        long total = 1;
        for (int m = 1; m <= limit / 2; m += 2) {
            if (composite[m] || composite[m / 2 + 1]) continue;
            // For prime m, divisors 1 and 2 cover both factor pairs.
            if (m == 1 || !composite[m / 2] || valid(2 * m, composite, small)) total += 2 * m;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
