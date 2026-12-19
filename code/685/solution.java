class Solver {
    static final long MOD = 1000000007;
    static final long CAP = 10000000000000000L;

    static long power(long e) {
        long base = 10, ans = 1;
        while (e > 0) {
            if (e%2 == 1) ans = ans*base % MOD;
            base = base*base % MOD;
            e /= 2;
        }
        return ans;
    }

    // Saturate above the largest requested rank before multiplying.
    static long ways(long len, long h) {
        if (h > 9*len) return 0;
        h = Math.min(h, 9*len-h);
        if (h > 10) {
            long total = 0;
            for (int d = 0; d <= 9; ++d) {
                total += ways(len-1, h-d);
                if (total >= CAP) return CAP;
            }
            return total;
        }
        long count = 1;
        for (long i = 1; i <= h; ++i) {
            if (count > 2*CAP*i/(len+i-1)) return CAP;
            count = count*(len+i-1)/i;
        }
        return h == 10 ? count-len : count;
    }

    static long firstTwo(long len, long p) {
        // Number of deficit-two strings with a non-nine in the first p places.
        long b = 2*len+1-p;
        if (p > 2*CAP/b) return CAP;
        return p*b/2;
    }

    static long selectNumber(long target, long rank) {
        long len = (target+8)/9, h = 9*len-target;
        while (ways(len, h) < rank) {
            ++len;
            h += 9;
        }
        long ans = power(len)-1;
        while (h > 0) {
            if (h == 1) {
                ans -= power(len-rank);
                break;
            }
            if (h == 2) {
                long lo = 0, hi = len;
                while (lo+1 < hi) {
                    long mid = (lo+hi)/2;
                    if (firstTwo(len, mid) < rank) lo = mid;
                    else hi = mid;
                }
                rank -= firstTwo(len, lo);
                len -= lo;
            }
            --len;
            for (long d = h < 9 ? h : 9; d > 0; --d) {
                long count = ways(len, h-d);
                if (rank <= count) {
                    ans -= d*power(len);
                    h -= d;
                    break;
                }
                rank -= count;
            }
        }
        return (ans%MOD+MOD)%MOD;
    }

    static long solve(int n) {
        long ans = 0;
        for (long i = 1; i <= n; ++i) ans += selectNumber(i*i*i, i*i*i*i);
        return ans % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000));
    }
}
