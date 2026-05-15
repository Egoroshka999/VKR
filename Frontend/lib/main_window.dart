import 'package:flutter/material.dart';
import 'package:frontend/widgets/pages/catalog_page.dart';
import 'package:frontend/widgets/pages/home_page.dart';
import 'package:frontend/widgets/pages/loyalty_card_page.dart';
import 'package:frontend/widgets/pages/profile_page.dart';

class MainWindow extends StatefulWidget {
  @override
  _MainWindowState createState() => _MainWindowState();
}

class _MainWindowState extends State<MainWindow> {
  int _currentIndex = 0;

  final List<Widget> _pages = [
    HomePage(),
    CatalogPage(),
    LoyaltyCardPage(),
    ProfilePage(),
  ];

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: _pages[_currentIndex],
      bottomNavigationBar: Theme(
        data: Theme.of(context).copyWith(
          highlightColor: Colors.transparent,
        ),
        child: BottomNavigationBar(
          currentIndex: _currentIndex,
          onTap: (index) => setState(() => _currentIndex = index),
          items: const [
            BottomNavigationBarItem(icon: Icon(Icons.home), label: 'Главная'),
            BottomNavigationBarItem(icon: Icon(Icons.manage_search), label: 'Каталог'),
            BottomNavigationBarItem(icon: Icon(Icons.credit_card), label: 'Карта'),
            BottomNavigationBarItem(icon: Icon(Icons.person), label: 'Профиль'),
          ],
          selectedItemColor: Colors.green,
          unselectedItemColor: Colors.grey,
          // по желанию:
          // type: BottomNavigationBarType.fixed,
          // backgroundColor: const Color(0xFF111113),
          // elevation: 0,
        ),
      ),
    );
  }
}
