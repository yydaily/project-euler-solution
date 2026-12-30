class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }


    static long power(int b, int k) {
        long p = 1;
        for (int i = 0; i < k; ++i) p *= b;
        return p;
    }

    static boolean uniqueDigits(long a, long b, long c, int base) {
        int bits = 0;
        for (int i = 0; i < 3; ++i) {
            long x = i == 0 ? a : i == 1 ? b : c;
            while (x != 0) {
                int bit = 1 << (x%base);
                if ((bits & bit) != 0) return false;
                bits |= bit;
                x /= base;
            }
        }
        return true;
    }

    static long scan(int base, long ua, long ub, long uc) {
        int q = base-1;
        long[] steps = new long[q];
        for (int r = 0; r < q; ++r) steps[r] = q/gcd(r, q);
        long total = 0;
        for (long m = 2; m*m < uc && m < ua; ++m) {
            for (long edge = 1; edge <= m/2; ++edge) {
                if (edge*(2*m-edge) >= ua) break;
                for (int side = 0; side < (2*edge == m ? 1 : 2); ++side) {
                    long v = side == 0 ? edge : m-edge;
                    if ((m-v)%3 == 0) continue;
                    long x = m*m-v*v, y = 2*m*v+v*v, c = m*m+m*v+v*v;
                    long a = Math.min(x,y), b = Math.max(x,y);
                    if (a >= ua || b >= ub || c >= uc) continue;
                    long hi = Math.min((ua-1)/a, Math.min((ub-1)/b, (uc-1)/c));
                    long lo = 1+Math.max((ua/base-1)/a, Math.max((ub/base-1)/b, (uc/base-1)/c));
                    if (lo > hi) continue;
                    long step = steps[(int)((a+b+c)%q)];
                    if (base%2 == 1 && step%2 == 1) continue;
                    long offset = base%2 == 1 ? step/2 : 0;
                    lo += (offset+step-lo%step)%step;
                    if (lo > hi || gcd(m,v) != 1) continue;
                    for (long t = lo; t <= hi; t += step) {
                        if (uniqueDigits(t*a, t*b, t*c, base)) total += t*c;
                    }
                }
            }
        }
        return total;
    }

    static long solve() {
        long total = 0;
        for (int b = 9; b <= 18; ++b) {
            for (int k = (b+2)/3; k <= (b+2)/2; ++k) {
                for (int j = k-1; j <= k; ++j) {
                    int i = b-j-k;
                    if (i >= 1 && i <= j) total += scan(b, power(b,i), power(b,j), power(b,k));
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
