import java.math.BigInteger;
import java.util.Arrays;

class Solver {
    static final long PI = 3141592653589793238L;

    // Sum the exponential series with ten extra guard digits.
    static long value(int k, int n) {
        BigInteger term = BigInteger.TEN.pow(28), sum = BigInteger.ZERO;
        for (int i = 1; term.signum() != 0; i++) {
            term = term.multiply(BigInteger.valueOf(k)).divide(BigInteger.valueOf(n*i));
            sum = sum.add(term);
        }
        return sum.divide(BigInteger.TEN.pow(10)).longValueExact();
    }

    static int squares(long[] v, long total) {
        int j = v.length-1;
        for (int i = 0; i <= j; i++) {
            while (v[i]+v[j] > total) j--;
            if (v[i]+v[j] == total) return i*i+j*j;
        }
        throw new AssertionError();
    }

    static int solve(int n) {
        long[] v = new long[2*n+1];
        int last = 0;
        while (v[last] <= PI) {
            last++;
            v[last] = value(last, n);
        }
        v = Arrays.copyOf(v, last+1);
        // A single term above pi gives an upper bound on both pair sums.
        int size = 0;
        int[] end = new int[last+1];
        for (int i = 0, j = last; i <= j; i++) {
            while (v[i]+v[j] > v[last]) j--;
            end[i] = j;
            if (j >= i) size += j-i+1;
        }
        long[] sums = new long[size];
        int pos = 0;
        for (int i = 0; i <= last; i++)
            for (int j = i; j <= end[i]; j++)
                sums[pos++] = v[i]+v[j];
        Arrays.sort(sums);

        long best = PI, left = 0, right = 0;
        for (int i = 0, j = size-1; i <= j; ) {
            long diff = sums[i]+sums[j]-PI;
            if (Math.abs(diff) < best) {
                best = Math.abs(diff);
                left = sums[i];
                right = sums[j];
            }
            if (diff < 0) i++;
            else j--;
        }
        return squares(v, left)+squares(v, right);
    }

    public static void main(String[] args) {
        System.out.println(solve(10000));
    }
}
