#include <algorithm>
#include <array>
#include <iomanip>
#include <iostream>
#include <numeric>
#include <random>

int main() {
    constexpr int stay = -1, railway = -2, utility = -3, back = -4;
    std::mt19937 rng(84);
    std::array<int, 40> visits{};
    for (int game = 0; game < 128; ++game) {
        std::array<int, 16> chest;
        chest.fill(stay);
        chest[0] = 0;
        chest[1] = 10;
        std::array<int, 16> chance = {0, 10, 11, 24, 39, 5, railway, railway, utility, back,
                                      stay, stay, stay, stay, stay, stay};
        std::shuffle(chest.begin(), chest.end(), rng);
        std::shuffle(chance.begin(), chance.end(), rng);
        int pos = 0, doubles = 0, cc = 0, ch = 0;
        // Eight independent pairs of four-sided dice fit in one 32-bit draw.
        std::mt19937::result_type bits = 0;
        for (int roll = 0; roll < 100000; ++roll) {
            if (roll % 8 == 0)
                bits = rng();
            int a = (bits & 3) + 1, b = ((bits >> 2) & 3) + 1;
            bits >>= 4;
            doubles = a == b ? doubles + 1 : 0;
            pos = (pos + a + b) % 40;
            if (doubles == 3 || pos == 30) {
                pos = 10;
                doubles = 0;
            }
            if (pos == 7 || pos == 22 || pos == 36) {
                int card = chance[ch];
                ch = (ch + 1) % 16;
                if (card == railway)
                    pos = pos == 7 ? 15 : (pos == 22 ? 25 : 5);
                else if (card == utility)
                    pos = pos == 22 ? 28 : 12;
                else if (card == back)
                    pos -= 3;
                else if (card != stay) {
                    pos = card;
                    if (pos == 10)
                        doubles = 0;
                }
            }
            // CH3 can send us back three squares to CC3.
            if (pos == 2 || pos == 17 || pos == 33) {
                int card = chest[cc];
                cc = (cc + 1) % 16;
                if (card != stay) {
                    pos = card;
                    if (pos == 10)
                        doubles = 0;
                }
            }
            ++visits[pos];
        }
    }
    std::array<int, 40> order;
    std::iota(order.begin(), order.end(), 0);
    std::sort(order.begin(), order.end(), [&](int a, int b) { return visits[a] > visits[b]; });
    for (int i = 0; i < 3; ++i)
        std::cout << std::setfill('0') << std::setw(2) << order[i];
    std::cout << '\n';
}
