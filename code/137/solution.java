class Solver {
    public static void main(String[] args) {
        // At index k the pair is (F[2k], F[2k+1]).
        long a = 1, b = 2;
        for (int k = 1; k < 15; k++) {
            a += b;
            b += a;
        }
        System.out.println(a * b);
    }
}
