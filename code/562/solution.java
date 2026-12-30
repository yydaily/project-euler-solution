class Solver {
    static boolean fits(long x, long y, long gap) {
        // Test the two closest parity-compatible values on either side of a*x/y.
        for (long a = x%2; a*a <= gap; a += 2) {
            long b = a*x/y;
            b -= (b+y)%2;
            for (long t = b; t <= b+2; t += 2) {
                if (a*a+t*t+2*Math.abs(a*x-t*y) <= gap) return true;
            }
        }
        return false;
    }

    static long inverse(long x, long y) {
        long mod = y, a = 1, b = 0;
        while (y != 0) {
            long r = x%y, next = a-x/y*b;
            x = y;
            y = r;
            a = b;
            b = next;
        }
        return x == 1 ? (a+mod)%mod : -1;
    }

    static long isqrt(long x) {
        long y = (long)Math.sqrt(x);
        if (y*y > x) return y-1;
        return (y+1)*(y+1) <= x ? y+1 : y;
    }

    static long solve(long r) {
        long cap = 4*r*r, best = cap-Math.min(10000L, 4*r-2);
        long projection = cap, side1 = 0, side2 = 0;
        long gap = cap-best, maxX = isqrt(cap/2);
        // For a possible doubled midpoint (a,-b), bound t = b*x+a*y first.
        for (long a = 0; a*a <= gap; ++a) {
            for (long b = 0; a*a+b*b <= gap; ++b) {
                long h = a*a+b*b;
                if (h == 0) continue;
                long limit = (gap-h)/2;
                long lower = h*(cap-gap)-limit*limit;
                long upper = isqrt(h*(cap-h));
                if (upper*upper < lower) continue;
                long lo = Math.max(1L, (b*isqrt(lower)-a*limit)/h);
                long hi = Math.min(maxX, (b*upper+a*limit)/h);
                for (long x = lo; x <= hi; ++x) {
                    long y = isqrt(cap-x*x);
                    for (; y >= x; --y) {
                        long length = x*x+y*y;
                        if (length < best) break;
                        long v = inverse(x,y);
                        if (v < 0 || !fits(x,y,cap-length)) continue;
                        long u = (x*v-1)/y;
                        long dot = x*u+y*v;
                        long near = Math.min(dot, length-dot);
                        if (length > best || near < projection) {
                            best = length;
                            projection = near;
                            side1 = u*u+v*v;
                            side2 = (x-u)*(x-u)+(y-v)*(y-v);
                        }
                    }
                }
            }
        }
        if (side1 == 0) throw new IllegalStateException("widen search band");
        java.math.BigInteger product = java.math.BigInteger.valueOf(best);
        product = product.multiply(java.math.BigInteger.valueOf(side1)).multiply(java.math.BigInteger.valueOf(side2));
        return product.sqrt().add(java.math.BigInteger.valueOf(r)).divide(java.math.BigInteger.valueOf(2*r)).longValueExact();
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
