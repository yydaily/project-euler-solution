import java.math.BigInteger;
class Solver {
    static final long MOD = 136101521;
    static final BigInteger LIMIT = BigInteger.TEN.pow(35);

    static BigInteger value(long k, int i, int j) {
        BigInteger x = BigInteger.ZERO, y = BigInteger.ONE, left = y;
        BigInteger factor = BigInteger.valueOf(4*k+2);
        for (int r = 1; r < j; ++r) {
            if (r == i) left = y;
            BigInteger next = factor.multiply(y).subtract(x);
            x = y;
            y = next;
        }
        return BigInteger.valueOf(k).multiply(BigInteger.valueOf(k+1))
                .shiftRight(1).multiply(left).multiply(y);
    }

    static long subtotal(int i, int j) {
        long lo = 0, hi = 1;
        while (value(hi,i,j).compareTo(LIMIT) <= 0) {
            lo = hi;
            hi *= 2;
        }
        while (hi-lo > 1) {
            long mid = (hi+lo)/2;
            if (value(mid,i,j).compareTo(LIMIT) <= 0) lo = mid;
            else hi = mid;
        }
        int size = (int)Math.min(lo, i+j+1);
        long[] row = new long[size];
        BigInteger m = BigInteger.valueOf(MOD);
        for (int k = 1; k <= size; ++k) row[k-1] = value(k,i,j).mod(m).longValue();
        long total = 0;
        BigInteger choose = BigInteger.ONE;
        for (int r = 0; r < size; ++r) {
            choose = choose.multiply(BigInteger.valueOf(lo-r)).divide(BigInteger.valueOf(r+1));
            total = (total+choose.mod(m).longValue()*row[0])%MOD;
            for (int s = 0; s+1 < size-r; ++s)
                row[s] = (row[s+1]-row[s]+MOD)%MOD;
        }
        return total;
    }

    static int gcd(int a, int b) {
        return b == 0 ? a : gcd(b, a%b);
    }

    static long solve() {
        long total = 0;
        for (int j = 2; value(1,1,j).compareTo(LIMIT) <= 0; ++j)
            for (int i = 1; i < j; ++i)
                if (gcd(i,j) == 1) total += subtotal(i,j);
        return total%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
