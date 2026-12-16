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
        long[] prefix = new long[primes.cardinality() + 1];
        int count = 0, maxLength = 0;
        for (int p = primes.nextSetBit(2); p >= 0; p = primes.nextSetBit(p + 1)) {
            prefix[count + 1] = prefix[count] + p;
            count++;
            if (prefix[count] < limit) {
                maxLength = count;
            }
        }

        for (int length = maxLength; length > 0; length--) {
            for (int end = length; end <= count; end++) {
                long sum = prefix[end] - prefix[end - length];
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
