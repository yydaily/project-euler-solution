class Solver {
    public static void main(String[] args) {
        final long n = 1000, half = n / 2;
        // Sum a(a-1) and subtract a once more for every even a.
        System.out.println(n * (n - 1) * (n + 1) / 3 - half * (half + 1));
    }
}
