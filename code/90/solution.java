import java.util.ArrayList;
import java.util.List;

class Solver {
    private static boolean displaysSquares(int a, int b) {
        for (int i = 1; i <= 9; i++) {
            int tens = 1 << (i * i / 10);
            int units = 1 << (i * i % 10);
            boolean forward = (a & tens) != 0 && (b & units) != 0;
            boolean reverse = (b & tens) != 0 && (a & units) != 0;
            if (!forward && !reverse)
                return false;
        }
        return true;
    }

    public static void main(String[] args) {
        final int reversible = (1 << 6) | (1 << 9);
        List<Integer> cubes = new ArrayList<>();
        for (int mask = 0; mask < (1 << 10); mask++) {
            if (Integer.bitCount(mask) != 6)
                continue;
            // Keep one entry per original labeling, even if display masks coincide.
            cubes.add((mask & reversible) != 0 ? mask | reversible : mask);
        }
        int total = 0;
        for (int i = 0; i < cubes.size(); i++)
            for (int j = i; j < cubes.size(); j++)
                if (displaysSquares(cubes.get(i), cubes.get(j)))
                    total++;
        System.out.println(total);
    }
}
