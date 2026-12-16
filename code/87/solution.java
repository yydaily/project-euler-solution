import java.util.ArrayList;
import java.util.BitSet;
import java.util.List;

class Solver {
    public static void main(String[] args) {
        final int limit = 50_000_000;
        int root = (int) Math.sqrt(limit - 1);
        boolean[] composite = new boolean[root + 1];
        List<Integer> squares = new ArrayList<>();
        List<Integer> cubes = new ArrayList<>();
        List<Integer> fourths = new ArrayList<>();
        for (int p = 2; p <= root; p++) {
            if (composite[p])
                continue;
            for (int i = p * p; i <= root; i += p)
                composite[i] = true;
            long square = p * p;
            squares.add((int) square);
            if (square * p < limit)
                cubes.add((int) (square * p));
            if (square * square < limit)
                fourths.add((int) (square * square));
        }

        BitSet seen = new BitSet(limit);
        for (int fourth : fourths) {
            for (int cube : cubes) {
                int base = fourth + cube;
                if (base + squares.get(0) >= limit)
                    break;
                for (int square : squares) {
                    if (base + square >= limit)
                        break;
                    seen.set(base + square);
                }
            }
        }
        System.out.println(seen.cardinality());
    }
}
