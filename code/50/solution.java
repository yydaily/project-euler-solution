import java.util.ArrayList;
import java.util.BitSet;

class Solver {
    static int longestPrimeSum(int limit) {
        if (limit <= 2) {
            return 0;
        }

        BitSet primes = new BitSet(limit);
        primes.set(2, limit);
        for (int p = 2; p * p < limit; p++) {
            if (primes.get(p)) {
                for (int m = p * p; m < limit; m += p) {
                    primes.clear(m);
                }
            }
        }

        // The first k primes give the smallest possible sum of length k.
        ArrayList<Long> prefix = new ArrayList<>();
        prefix.add(0L);
        int p = primes.nextSetBit(2);
        while (p >= 0 && prefix.get(prefix.size() - 1) < limit) {
            prefix.add(prefix.get(prefix.size() - 1) + p);
            p = primes.nextSetBit(p + 1);
        }
        int maxLength = prefix.size() - 1;
        if (prefix.get(maxLength) >= limit) {
            maxLength--;
        }

        for (int length = maxLength; length > 0; length--) {
            for (int end = length; ; end++) {
                // Extend the shared prefix only when the window needs another prime.
                if (end == prefix.size()) {
                    if (p < 0) {
                        break;
                    }
                    prefix.add(prefix.get(end - 1) + p);
                    p = primes.nextSetBit(p + 1);
                }
                long sum = prefix.get(end) - prefix.get(end - length);
                if (sum >= limit) {
                    break;  // Moving a fixed-length window right only increases its sum.
                }
                if (primes.get((int) sum)) {
                    return (int) sum;
                }
            }
        }
        return 0;
    }

    public static void main(String[] args) {
        System.out.println(longestPrimeSum(1_000_000));
    }
}
