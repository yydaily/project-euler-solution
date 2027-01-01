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
        String s = square(r);
        if (count == 1) return delta(s + zeros);
        int pos = s.length() - width - 1;
        int high = pos < 0 ? 0 : s.charAt(pos)-'0';
        int step = 2*(int)(r % 5), period = step == 0 ? 1 : 5;
        String suffix = s.substring(pos+1) + zeros;
        long total = 0;
        for (int d = 0; d < period; ++d) {
            if (high >= leading) {
                // Equal next digits may give different higher digits.
                for (long y = r + d*place; y < 10*place; y += period*place)
                    total += visit(y, place*10, count/10, width+1, high, zeros);
            } else {
                long diff = delta((char)('0'+high) + suffix);
                total += (count/period % mod)*diff % mod;
                if (d == 0 && pos < 0) total += delta(suffix) - diff;
            }
            high = (high + step) % 10;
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
