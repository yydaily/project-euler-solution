class Solver {
    static long multisets(long types) {
        long result = 1;
        for (int i = 1; i <= 8; ++i)
            result = result*(types+i-1)/i;
        return result;
    }

    static long solve(long n) {
        long types = (n*n*n + 2*n)/3;
        // Without a monochromatic corner the total twist has three classes.
        return multisets(types) + 2*multisets(types-n);
    }

    public static void main(String[] args) {
        System.out.println(solve(10));
    }
}
