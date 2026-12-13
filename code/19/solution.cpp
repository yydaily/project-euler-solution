#include <iostream>
using namespace std;

bool isSunday(int y, int m, int d) {
    // Zeller's congruence treats January and February as months 13 and 14 of the previous year.
    if (m <= 2) {
        m += 12;
        --y;
    }
    return (d + 1 + 2 * m + 3 * (m + 1) / 5 + y + y / 4 - y / 100 + y / 400) % 7 == 0;
}

int main() {
    int sundays = 0;
    for (int year = 1901; year <= 2000; ++year)
        for (int month = 1; month <= 12; ++month)
            sundays += isSunday(year, month, 1);

    cout << sundays << '\n';
    return 0;
}
