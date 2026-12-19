import java.math.BigInteger;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;

class Solver {
    static final int MOD = 1000000007;
    record Divisor(BigInteger value, long weight) {}

    static long prefix(List<Divisor> a, List<Divisor> b, BigInteger bound) {
        int j = 0;
        long total = 0, subtotal = 0;
        for (int i = a.size()-1; i >= 0; --i) {
            Divisor x = a.get(i);
            while (j < b.size() && x.value.multiply(b.get(j).value).compareTo(bound) <= 0)
                subtotal = (subtotal+b.get(j++).weight)%MOD;
            total = (total+x.weight*subtotal)%MOD;
        }
        return total;
    }

    public static void main(String[] args) {
        var a = new ArrayList<Divisor>();
        var b = new ArrayList<Divisor>();
        a.add(new Divisor(BigInteger.ONE, 1));
        b.add(new Divisor(BigInteger.ONE, 1));
        for (int p = 2; p <= 70; ++p) {
            boolean prime = true;
            for (int d = 2; d*d <= p; ++d) if (p%d == 0) prime = false;
            if (!prime) continue;
            int e = 0;
            for (int q = 70/p; q > 0; q /= p) e += q;
            if (a.size() > b.size()) {
                var temp = a;
                a = b;
                b = temp;
            }
            int size = a.size();
            BigInteger factor = BigInteger.valueOf(p);
            a.ensureCapacity(size*(e+1));
            for (int i = 0; i < size*e; ++i) {
                Divisor x = a.get(i);
                a.add(new Divisor(x.value.multiply(factor), -p*x.weight%MOD));
            }
        }
        a.sort(Comparator.comparing(Divisor::value));
        b.sort(Comparator.comparing(Divisor::value));
        long result = prefix(a, b, BigInteger.TEN.pow(60))
                    - prefix(a, b, BigInteger.TEN.pow(20).subtract(BigInteger.ONE));
        System.out.println((result%MOD+MOD)%MOD);
    }
}
