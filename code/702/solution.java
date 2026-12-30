class Solver {
    // For f(j) = floor(a*j/q), sum 3*f(j), 3*j*f(j) and 3*f(j)*(f(j)+1)/2.
    // Keep only the low 64 bits until the final inversion count is formed.
    static long[] floorSums(long a, long q, long n) {
        if (n == 0) return new long[3];
        long t = a/q, b = a%q, h = b*n/q;
        long tri = n*(n+1)/2;
        long[] s = floorSums(q, b, h);
        long x = 3*n*h-s[0];
        long y = 3*tri*h-s[2];
        long z = 3*n*(h*(h+1)/2)-s[1];
        return new long[]{x+3*t*tri, y+t*tri*(2*n+1),
                          z+t*y+t*t*tri*(n-1)+3*(t*(t+1)/2)*tri};
    }

    static long inversions(long step, long q, long length) {
        long[] s = floorSums(step, q, length);
        return (3*s[1]-(2*length+1)*s[0])/3;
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
