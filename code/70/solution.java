import java.util.ArrayList;
import java.util.List;

class Solver {
    private static boolean sameDigits(int a, int b) {
        int[] counts = new int[10];
        for (; a > 0; a /= 10)
            counts[a % 10]++;
        for (; b > 0; b /= 10)
            counts[b % 10]--;
        for (int count : counts)
            if (count != 0)
                return false;
        return true;
    }

    public static void main(String[] args) {
        final int limit = 9_999_999;
        final int cutoff = 215; // 215^3 <= limit < 216^3.
        final int maxPrime = limit / (cutoff + 1);
        boolean[] composite = new boolean[maxPrime + 1];
        List<Integer> primes = new ArrayList<>();
        for (int p = 2; p <= maxPrime; p++) {
            if (composite[p])
                continue;
            if (p > cutoff)
                primes.add(p);
            for (int j = p * p; j <= maxPrime; j += p)
                composite[j] = true;
        }

        // A factor <= 215 forces n/phi(n) >= 215/214. Require a strict improvement.
        long best = cutoff, bestPhi = cutoff - 1;
        int high = 0;
        for (int i = primes.size() - 1; i >= 0; i--) {
            int p = primes.get(i);
            if (p * p > limit)
                continue;
            if (p * bestPhi >= (p - 1) * best)
                break;
            // As p decreases, the largest feasible q never decreases.
            while (high < primes.size() && p * primes.get(high) <= limit)
                high++;
            for (int j = high - 1; j > i; j--) {
                int q = primes.get(j);
                int n = p * q;
                int phi = (p - 1) * (q - 1);
                if (n * bestPhi >= best * phi)
                    break;  // Smaller q only increases the ratio.
                if ((n - phi) % 9 != 0)
                    continue;
                if (sameDigits(n, phi)) {
                    best = n;
                    bestPhi = phi;
                    break;
                }
            }
        }
        if (best == cutoff)
            throw new IllegalStateException("No candidate below the ratio bound");
        System.out.println(best);
    }
}
