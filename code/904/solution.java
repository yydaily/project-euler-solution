class Solver {
    static long perimeter(double degrees, long limit) {
        double angle = degrees * Math.acos(-1.0) / 180;
        double root = Math.tan(Math.asin(4*Math.tan(angle)/3)/4);
        double error = 1, area = 0;
        long result = 0;
        for (double target : new double[]{root, (1-root)/(1+root)}) {
            long a = 0, b = 1, c = 1, d = 1;
            while (true) {
                long p = a+c, q = b+d;
                if (p*p+q*q > limit) break;
                if (p < target*q) {
                    a = p;
                    b = q;
                } else {
                    c = p;
                    d = q;
                }
            }
            for (int k = 0; k < 2; ++k) {
                long p = k == 0 ? a : c, q = k == 0 ? b : d;
                if (p == 0 || p == q) continue;
                long u = q*q-p*p, v = 2*p*q, w = q*q+p*p;
                if (w % 2 == 0) {
                    u /= 2;
                    v /= 2;
                    w /= 2;
                }
                long scale = limit / w;
                double delta = Math.abs(Math.atan(1.5*(u/(double)w)*(v/(double)w)) - angle);
                double size = (double)u*v*scale*scale;
                if (delta < error || (delta == error && size > area)) {
                    error = delta;
                    area = size;
                    result = (u+v+w)*scale;
                }
            }
        }
        return result;
    }

    static long solve() {
        long sum = 0;
        for (int i = 1; i <= 45000; ++i)
            sum += perimeter(Math.cbrt(i), 10000000000L);
        return sum;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
