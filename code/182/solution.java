class Solver {
    static int gcd(int a, int b) {
        while (b != 0) {
            int r = a % b;
            a = b;
            b = r;
        }
        return a;
    }

    public static void main(String[] args) {
        final int phi = (1009 - 1) * (3643 - 1);
        long total = 0;
        // For these primes the minimum requires e = 3 (mod 4).
        for (int e = 3; e < phi; e += 4) {
            if (gcd(e, phi) == 1 && gcd(e - 1, phi) == 2) total += e;
        }
        System.out.println(total);
    }
}
