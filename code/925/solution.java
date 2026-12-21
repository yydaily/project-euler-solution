import java.math.BigInteger;
class Solver {
    static final long mod = 1000000007;

    static String square(long r) {
        BigInteger v = BigInteger.valueOf(r);
        return v.multiply(v).toString();
    }

    static long value(char[] digits) {
        long v = 0;
        for (char c : digits) v = (v*10 + c-'0') % mod;
        return v;
    }

    static long delta(String s) {
        char[] d = s.toCharArray();
        long old = value(d);
        int i = d.length-2;
        while (i >= 0 && d[i] >= d[i+1]) --i;
        if (i < 0) return -old;
        int j = d.length-1;
        while (d[j] <= d[i]) --j;
        char tmp = d[i];
        d[i] = d[j];
        d[j] = tmp;
        for (int l = i+1, h = d.length-1; l < h; ++l, --h) {
            tmp = d[l];
            d[l] = d[h];
            d[h] = tmp;
        }
        return value(d)-old;
    }

    static long visit(long r, long place, long count, int width, int leading, String zeros) {
        if (count == 1) return delta(square(r) + zeros);
        long total = 0;
        for (long y = r; y < 10*place; y += place) {
            String s = square(y);
            int pos = s.length() - width - 1;
            int high = pos < 0 ? 0 : s.charAt(pos)-'0';
            if (high >= leading) {
                total += visit(y, place*10, count/10, width+1, high, zeros);
            } else {
                String tail = (pos < 0 ? "0" + s : s.substring(pos)) + zeros;
                long diff = delta(tail);
                total += (count/10 % mod)*diff % mod;
                if (pos < 0) total += delta(s + zeros) - diff;
            }
        }
        return total % mod;
    }

    static long solve(int k) {
        long n = 1;
        for (int i = 0; i < k; ++i) n *= 10;
        long x = n % mod;
        long total = x*(x-1) % mod * (2*x-1) % mod * 166666668 % mod;
        for (int t = 0; t < k; ++t) {
            n /= 10;
            for (int r = 1; r <= 9; ++r)
                total += visit(r, 10, n, 1, r*r%10, "0".repeat(2*t));
        }
        return (total % mod + mod) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(16));
    }
}
