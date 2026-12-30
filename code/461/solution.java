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

    static long[] pairs(long[] v, long lo, long hi) {
        int size = 0, n = v.length;
        int[] begin = new int[n], end = new int[n];
        for (int i = 0, l = n, r = n; i < n; i++) {
            while (l > 0 && v[i]+v[l-1] >= lo) l--;
            while (r > 0 && v[i]+v[r-1] > hi) r--;
            begin[i] = Math.max(i, l);
            end[i] = r;
            size += Math.max(0, r-begin[i]);
        }
        long[] sums = new long[size];
        int pos = 0;
        for (int i = 0; i < n; i++)
            for (int j = begin[i]; j < end[i]; j++)
                sums[pos++] = v[i]+v[j];
        Arrays.sort(sums);
        return sums;
    }

    static int solve(int n) {
        long[] v = new long[2*n+1];
        int last = 0;
        while (v[last] <= PI) {
            last++;
            v[last] = value(last, n);
        }
        v = Arrays.copyOf(v, last+1);
        long limit = v[last], best = limit-PI, left = 0, right = limit;
        // Only the smaller pair needs to be partitioned.
        long step = limit/2/(1+n/160)+1;
        for (long lo = 0; lo <= limit/2 && best > 0; lo += step) {
            long hi = Math.min(limit/2, lo+step-1);
            long[] a = pairs(v, lo, hi);
            long[] b = pairs(v, PI-hi-best, PI-lo+best);
            for (int i = 0, j = b.length-1; i < a.length && j >= 0; ) {
                long diff = a[i]+b[j]-PI;
                if (Math.abs(diff) < best) {
                    best = Math.abs(diff);
                    left = a[i];
                    right = b[j];
                }
                if (diff < 0) i++;
                else j--;
            }
        }
        return squares(v, left)+squares(v, right);
    }

    public static void main(String[] args) {
        System.out.println(solve(10000));
    }
}
