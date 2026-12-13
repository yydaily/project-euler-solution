#include <iostream>
using namespace std;

bool isLeapYear(int year) { return year % 400 == 0 || (year % 4 == 0 && year % 100 != 0); }

int daysInMonth(int year, int month) {
    constexpr int days[] = {31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31};
    if (month == 2 && isLeapYear(year))
        return 29;
    return days[month - 1];
}

int main() {
    int weekday = 1; // 1 Jan 1900 was Monday. Sunday is 0.
    int sundays = 0;
    for (int year = 1900; year <= 2000; ++year) {
        for (int month = 1; month <= 12; ++month) {
            if (year >= 1901 && weekday == 0)
                ++sundays;
            weekday = (weekday + daysInMonth(year, month)) % 7;
        }
    }
    cout << sundays << '\n';
    return 0;
}
