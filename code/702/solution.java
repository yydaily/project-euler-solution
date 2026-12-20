class Solver {
    static long inversions(long step, long q, long length) {
        long total = 0, prefix = 0, r = 0;
        for (long j = 1; j <= length; ++j) {
            r = (r+step)%q;
            total += (2*prefix-(j-1)*r)/q;
            prefix += r;
        }
        return total;
    }

    // Lift the inverse of an odd number one binary digit at a time.
    static long inverse(long n, long q) {
        long x = 1;
        for (long bit = 2; bit < q; bit *= 2)
            if ((n*x & bit) != 0) x += bit;
        return x;
    }

    static long solve(long n) {
        long triangles = n*(3*n+1)/2, total = 0, q = 1;
        while (q < n) {
            long pairs = (q-1)*(q-2)/2;
            total += triangles-2*pairs+inversions(n%q, q, q-1);
            q *= 2;
        }
        // The last incomplete scale has n < q < 2n.
        long length = 2*n-q+1;
        long inv = length-1+inversions(inverse(n, q), q, length-1);
        return total+2*length+length*(length-1)/2+inv;
    }

    public static void main(String[] args) {
        System.out.println(solve(123456789));
    }
}
