import java.math.BigInteger;

class Solver {
    static int solve() {
        final int mod = 1000000007;
        BigInteger n = BigInteger.valueOf(7).pow(777);
        int size = n.bitLength();
        long[] poly = new long[size+1], choose = new long[size+1], next = new long[size+1];
        poly[0] = choose[0] = 1;
        for (int s = 1; s <= size; ++s) {
            for (int j = s; j > 0; --j)
                choose[j] = (choose[j] + choose[j-1]) % mod;
            for (int j = 0; j < s; ++j) {
                int k = 2*j + (n.testBit(s-1) ? 1 : 0);
                int lo = Math.max(0, k-s), hi = Math.min(k+1, s);
                long sum = 0;
                for (int i = lo; i < hi; ++i) {
                    sum += poly[i] * choose[k-i];
                    if ((i & 7) == 7) sum %= mod;
                }
                next[j] = sum % mod;
            }
            long[] temp = poly;
            poly = next;
            next = temp;
        }
        return (int)poly[0];
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
