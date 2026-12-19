class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }


    static void generate(int bound, int[] offsets, int[] legs, boolean fill) {
        for (int m = 2; m*m <= bound; ++m) {
            for (int r = 1+m%2; r < m; r += 2) {
                int a = m*m-r*r, b = 2*m*r;
                if (a+b > bound) break;
                if (gcd(m, r) != 1) continue;
                for (int k = 1; k <= bound/(a+b); ++k) {
                    int x = k*a, y = k*b;
                    if (2*x <= bound) {
                        if (fill) legs[--offsets[x]] = y;
                        else ++offsets[x];
                    }
                    if (2*y <= bound) {
                        if (fill) legs[--offsets[y]] = x;
                        else ++offsets[y];
                    }
                }
            }
        }
    }

    static long solve(int perimeter) {
        int bound = perimeter/2, size = bound/2+2;
        int[] offsets = new int[size], legs = new int[0];
        generate(bound, offsets, legs, false);
        for (int i = 1; i < size; ++i) offsets[i] += offsets[i-1];
        legs = new int[offsets[size-1]];
        generate(bound, offsets, legs, true);

        long total = 0;
        for (int x = 1; x <= bound/2; ++x) {
            int start = offsets[x], end = offsets[x+1];
            if (end-start < 2) continue;
            for (int i = start; i < end; ++i) {
                long y = legs[i];
                if (2*y+x >= bound) continue;
                long side = (long)Math.sqrt((long)x*x + y*y);
                long room = bound-x-side;
                if (room <= y) continue;
                for (int j = start; j < end; ++j) {
                    long h = legs[j]-y;
                    if (h <= y || h > room) continue;
                    long square = 4L*x*x + h*h;
                    long diag = (long)Math.sqrt(square);
                    if (diag*diag == square) total += 2*(x+h+side);
                }
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
