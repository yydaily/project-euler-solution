class Solver {
    static boolean isOddComposite(int n) {
        for (int d = 3; d * d <= n; d += 2)
            if (n % d == 0)
                return true;
        return false;
    }

    static long powerOfTen(int exponent, int modulus) {
        long result = 1, base = 10;
        while (exponent > 0) {
            if (exponent % 2 != 0)
                result = result * base % modulus;
            base = base * base % modulus;
            exponent /= 2;
        }
        return result;
    }

    public static void main(String[] args) {
        int total = 0, count = 0;
        for (int n = 3; count < 25; n += 2) {
            if (n % 3 == 0 || n % 5 == 0 || !isOddComposite(n))
                continue;
            // A(n) divides n-1 exactly when 10^(n-1) is 1 modulo 9n.
            if (powerOfTen(n - 1, 9 * n) == 1) {
                total += n;
                count++;
            }
        }
        System.out.println(total);
    }
}
