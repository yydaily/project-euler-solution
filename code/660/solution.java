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

    static int digits(long x, int base) {
        int bits = 0;
        while (x != 0) {
            bits |= 1 << (x%base);
            x /= base;
        }
        return bits;
    }

    static long scan(int base, long ua, long ub, long uc) {
        long total = 0;
        for (long m = 2; m*m < uc && m < ua; ++m) {
            long reach = Math.min(m/2, (ua-1)/m);
            for (long edge = 1; edge <= reach; ++edge) {
                for (int side = 0; side < (2*edge == m ? 1 : 2); ++side) {
                    long v = side == 0 ? edge : m-edge;
                    if ((m-v)%3 == 0) continue;
                    long x = m*m-v*v, y = 2*m*v+v*v, c = m*m+m*v+v*v;
                    long a = Math.min(x,y), b = Math.max(x,y);
                    long hi = Math.min((ua-1)/a, Math.min((ub-1)/b, (uc-1)/c));
                    if (hi == 0) continue;
                    long lo = 1+Math.max((ua/base-1)/a, Math.max((ub/base-1)/b, (uc/base-1)/c));
                    if (lo > hi || gcd(m,v) != 1) continue;
                    for (long t = lo; t <= hi; ++t) {
                        if ((t*(a+b+c)-base*(base-1)/2)%(base-1) != 0) continue;
                        int mask = digits(t*a,base) | digits(t*b,base) | digits(t*c,base);
                        if (mask == (1 << base)-1) total += t*c;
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
