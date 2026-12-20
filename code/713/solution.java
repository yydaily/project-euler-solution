class Solver {
    static long solve(long n) {
        long total = 0;
        for (long i = 1; i * i < n; ++i) {
            long last = (n - 1) / i;
            // Count (i,i) once and (i,j), (j,i) together for j > i.
            total += n - i * i + (last - i) * (2 * n - i * (i + 1 + last));
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
