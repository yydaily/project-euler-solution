class Solver {
    static long isqrt(long x) {
        long r = (long) Math.sqrt(x);
        while (r*r > x) --r;
        while ((r+1)*(r+1) <= x) ++r;
        return r;
    }

    static long floorSum(long n, long k, long root) {
        if (root*root == k) return root*n*(n+1)/2;
        // The current slope is (sqrt(k) + a) / b.
        long a = 0, b = 1, result = 0, sign = 1;
        while (n > 0) {
            long q = (root + a) / b, c = q*b - a;
            long m = (isqrt(k*n*n) - c*n) / b;
            result += sign * (q*n*(n+1)/2 + n*m);
            n = m;
            a = c;
            b = (k - c*c) / b;
            sign = -sign;
        }
        return result;
    }

    static long countPoints(long low, long high) {
        long total = 0;
        for (long k = 1; k <= high*high / ((low+1)*(low+1)); ++k) {
            long last = isqrt(high*high / k), root = isqrt(k);
            long points = (last - low) * (high + (root*root == k ? 1 : 0));
            points -= floorSum(last, k, root) - floorSum(low, k, root);
            total += k % 2 == 1 ? points : -points;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(countPoints(2000000, 1000000000));
    }
}
