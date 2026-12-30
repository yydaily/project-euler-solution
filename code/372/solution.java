class Solver {
    static long isqrt(long x) {
        long r = (long) Math.sqrt(x);
        while (r*r > x) --r;
        while ((r+1)*(r+1) <= x) ++r;
        return r;
    }

    static long floorSum(long n, long k, long root, long low) {
        if (root*root == k) return root*(n-low)*(n+low+1)/2;
        // The current slope is (sqrt(k) + a) / b.
        long a = 0, b = 1, result = 0, sign = 1;
        // Both endpoints share the same slope. Equal endpoints cancel.
        while (n > low) {
            long q = (root + a) / b, c = q*b - a;
            long m = (isqrt(k*n*n) - c*n) / b;
            long lower = (isqrt(k*low*low) - c*low) / b;
            result += sign * (q*(n-low)*(n+low+1)/2 + n*m - low*lower);
            n = m;
            low = lower;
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
            points -= floorSum(last, k, root, low);
            total += k % 2 == 1 ? points : -points;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(countPoints(2000000, 1000000000));
    }
}
