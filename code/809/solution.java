import java.math.BigInteger;

class Solver {
    static BigInteger solve() {
        BigInteger mod = BigInteger.TEN.pow(15);
        BigInteger tower = BigInteger.ONE;
        // Height 4 fixes the residue modulo 2^15, then one factor of 5 per level.
        for (int h = 1; h <= 4+15; ++h) {
            tower = BigInteger.TWO.modPow(tower, mod);
        }
        return tower.subtract(BigInteger.valueOf(3)).mod(mod);
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
