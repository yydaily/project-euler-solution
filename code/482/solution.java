class Solver {
    static int gcd(int a, int b) {
        while (b != 0) {
            int t = a%b;
            a = b;
            b = t;
        }
        return a;
    }
    static long solve(int perimeter) {
        int s = perimeter/2, limit = (int)(s/Math.sqrt(27));
        int[][] legs = new int[limit+1][];
        int[] size = new int[limit+1];
        // Group all Pythagorean triples by their short leg.
        for (int m = 2; m*m <= 2*s; m++) {
            for (int n = 1+m%2; n < m; n += 2) {
                if (gcd(m, n) != 1) continue;
                int a = m*m-n*n, b = 2*m*n;
                int r = Math.min(a,b), x = Math.max(a,b);
                for (int k = 1; k*r <= limit && k*x <= s; k++) {
                    int h = k*r;
                    if (legs[h] == null) legs[h] = new int[4];
                    if (size[h] == legs[h].length)
                        legs[h] = java.util.Arrays.copyOf(legs[h], size[h]*2);
                    legs[h][size[h]++] = k*x;
                }
            }
        }
        long total = 0;
        for (int r = 1; r <= limit; r++) {
            long rr = (long)r*r;
            for (int i = 0; i < size[r]; i++) {
                for (int j = 0; j <= i; j++) {
                    long x = legs[r][i], y = legs[r][j];
                    if (x+y >= s) continue;
                    long num = rr*(x+y), den = x*y-rr;
                    if (num%den != 0) continue;
                    long z = num/den;
                    if (z > Math.min(x,y) || x+y+z > s) continue;
                    total += 2*(x+y+z) + (long)Math.sqrt(x*x+rr)
                             + (long)Math.sqrt(y*y+rr) + (long)Math.sqrt(z*z+rr);
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
