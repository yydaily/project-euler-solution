class Solver {
    public static void main(String[] args) {
        int count = 0;
        for (int base = 1; base <= 9; base++) {
            // base^n >= 10^(n-1) iff n * (1 - log10(base)) <= 1.
            count += (int) (1 / (1 - Math.log10(base)));
        }
        System.out.println(count);
    }
}
