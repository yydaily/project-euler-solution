import java.util.Arrays;
import java.util.Collections;
import java.util.List;
import java.util.Random;

class Solver {
    private static final int STAY = -1, RAILWAY = -2, UTILITY = -3, BACK = -4;

    public static void main(String[] args) {
        Random rng = new Random(84);
        int[] visits = new int[40];
        for (int game = 0; game < 128; game++) {
            List<Integer> chest = Arrays.asList(0, 10, STAY, STAY, STAY, STAY, STAY, STAY,
                                                STAY, STAY, STAY, STAY, STAY, STAY, STAY, STAY);
            List<Integer> chance = Arrays.asList(0, 10, 11, 24, 39, 5, RAILWAY, RAILWAY, UTILITY,
                                                 BACK, STAY, STAY, STAY, STAY, STAY, STAY);
            Collections.shuffle(chest, rng);
            Collections.shuffle(chance, rng);
            int pos = 0, doubles = 0, cc = 0, ch = 0;
            // Eight independent pairs of four-sided dice fit in one 32-bit draw.
            int bits = 0;
            for (int roll = 0; roll < 100_000; roll++) {
                if (roll % 8 == 0)
                    bits = rng.nextInt();
                int a = (bits & 3) + 1, b = ((bits >>> 2) & 3) + 1;
                bits >>>= 4;
                doubles = a == b ? doubles + 1 : 0;
                pos = (pos + a + b) % 40;
                if (doubles == 3 || pos == 30) {
                    pos = 10;
                    doubles = 0;
                }
                if (pos == 7 || pos == 22 || pos == 36) {
                    int card = chance.get(ch);
                    ch = (ch + 1) % 16;
                    if (card == RAILWAY)
                        pos = pos == 7 ? 15 : (pos == 22 ? 25 : 5);
                    else if (card == UTILITY)
                        pos = pos == 22 ? 28 : 12;
                    else if (card == BACK)
                        pos -= 3;
                    else if (card != STAY) {
                        pos = card;
                        if (pos == 10)
                            doubles = 0;
                    }
                }
                // CH3 can send us back three squares to CC3.
                if (pos == 2 || pos == 17 || pos == 33) {
                    int card = chest.get(cc);
                    cc = (cc + 1) % 16;
                    if (card != STAY) {
                        pos = card;
                        if (pos == 10)
                            doubles = 0;
                    }
                }
                visits[pos]++;
            }
        }
        Integer[] order = new Integer[40];
        for (int i = 0; i < order.length; i++)
            order[i] = i;
        Arrays.sort(order, (a, b) -> Integer.compare(visits[b], visits[a]));
        System.out.printf("%02d%02d%02d%n", order[0], order[1], order[2]);
    }
}
